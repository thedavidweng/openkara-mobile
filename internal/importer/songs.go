package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/aiff"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
	_ "github.com/egoist/mygo/audio/vorbis"
	"github.com/thedavidweng/openkara/internal/library"
	"github.com/thedavidweng/openkara/internal/model"
)

type SongsReason string

const (
	SongsUnsupported SongsReason = "unsupported"
	SongsUnreadable  SongsReason = "unreadable"
	SongsInvalid     SongsReason = "invalid"
	SongsDuplicate   SongsReason = "duplicate"
	SongsNoSpace     SongsReason = "no_space"
	SongsFailed      SongsReason = "failed"
)

type SongsSkip struct {
	Path   string
	Reason SongsReason
	Err    error
}
type SongsProgress struct {
	Path                           string
	Done, Total, Imported, Skipped int
}
type SongsResult struct {
	Imported          []model.Song
	Skipped           []SongsSkip
	Canceled          bool
	Needed, Available uint64
	Err               error
}

func SongsSupported(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".m4a", ".aac", ".flac", ".wav", ".ogg", ".aiff", ".aif":
		return true
	}
	return false
}

// ImportSongs leaves source cleanup to the caller. Cancellation takes effect
// between files, so progress always describes completed library operations.
func ImportSongs(ctx context.Context, svc *library.Service, paths []string, progress func(SongsProgress)) SongsResult {
	var result SongsResult
	_, root, err := svc.ActiveLibraryDatabase()
	if err != nil {
		result.Err = err
		return result
	}
	result.Available, err = songsFreeBytes(root)
	if err != nil {
		result.Err = err
		return result
	}
	for _, path := range paths {
		if ctx.Err() != nil {
			result.Canceled = true
			return result
		}
		if info, e := os.Stat(path); e == nil && info.Mode().IsRegular() && SongsSupported(path) {
			result.Needed += uint64(info.Size())
		}
	}
	if result.Needed > result.Available {
		result.Needed = 0
		seen := map[string]bool{}
		for _, path := range paths {
			if ctx.Err() != nil {
				result.Canceled = true
				return result
			}
			if !SongsSupported(path) {
				continue
			}
			f, e := os.Open(path)
			if e != nil {
				continue
			}
			h := sha256.New()
			n, e := io.Copy(h, f)
			_ = f.Close()
			if e != nil {
				continue
			}
			id := hex.EncodeToString(h.Sum(nil))
			if seen[id] {
				continue
			}
			seen[id] = true
			existing, e := svc.GetSong(ctx, id)
			if e != nil {
				result.Err = e
				return result
			}
			if existing == nil {
				result.Needed += uint64(n)
			}
		}
		if result.Needed > result.Available {
			result.Err = syscall.ENOSPC
			return result
		}
	}
	for i, path := range paths {
		if ctx.Err() != nil {
			result.Canceled = true
			break
		}
		song, reason, err := songsImportOne(context.WithoutCancel(ctx), svc, path, songsFreeBytes)
		if reason != "" {
			result.Skipped = append(result.Skipped, SongsSkip{path, reason, err})
		} else {
			result.Imported = append(result.Imported, song)
		}
		if reason == SongsNoSpace {
			result.Err = syscall.ENOSPC
			return result
		}
		if progress != nil {
			progress(SongsProgress{path, i + 1, len(paths), len(result.Imported), len(result.Skipped)})
		}
	}
	return result
}

func songsFreeBytes(root string) (uint64, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(root, &fs); err != nil {
		return 0, err
	}
	return fs.Bavail * uint64(fs.Bsize), nil
}

func songsImportOne(ctx context.Context, svc *library.Service, path string, free func(string) (uint64, error)) (model.Song, SongsReason, error) {
	var zero model.Song
	if !SongsSupported(path) {
		return zero, SongsUnsupported, nil
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return zero, SongsUnreadable, err
	}
	f, err := os.Open(path)
	if err != nil {
		return zero, SongsUnreadable, err
	}
	defer f.Close()
	if err := songsValidate(f); err != nil {
		return zero, SongsInvalid, err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return zero, SongsUnreadable, err
	}
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return zero, SongsUnreadable, err
	}
	existing, err := svc.GetSong(ctx, hex.EncodeToString(h.Sum(nil)))
	if err != nil {
		return zero, SongsFailed, err
	}
	if existing != nil {
		return zero, SongsDuplicate, nil
	}
	_, root, err := svc.ActiveLibraryDatabase()
	if err != nil {
		return zero, SongsFailed, err
	}
	available, err := free(root)
	if err != nil {
		return zero, SongsFailed, err
	}
	if available < uint64(info.Size()) {
		return zero, SongsNoSpace, syscall.ENOSPC
	}
	res, err := svc.ImportSongs(ctx, []string{path}, model.ImportSongsOptions{})
	if errors.Is(err, syscall.ENOSPC) {
		return zero, SongsNoSpace, err
	}
	if err != nil {
		return zero, SongsFailed, err
	}
	if len(res.Failed) > 0 {
		return zero, SongsFailed, res.Failed[0].Error
	}
	if len(res.Imported) != 1 {
		return zero, SongsFailed, errors.New("library returned no song")
	}
	return res.Imported[0], "", nil
}

// Probe actual PCM, not just a container signature. Bound memory for long tracks.
func songsValidate(f *os.File) error {
	d, _, err := audio.NewDecoder(f)
	if err != nil {
		return err
	}
	if d.SampleRate() <= 0 || d.Channels() <= 0 || d.Channels() > 2 {
		return errors.New("unsupported audio parameters")
	}
	n, err := d.Read(make([]float32, 4096))
	if err != nil && err != io.EOF {
		return err
	}
	if n < d.Channels() {
		return io.ErrUnexpectedEOF
	}
	return nil
}
