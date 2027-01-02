package mobile

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework Foundation -framework UIKit
#import <Foundation/Foundation.h>
#import <UIKit/UIKit.h>
#include <string.h>
#include <stdlib.h>

static char *preferredLocalization(void) {
    @autoreleasepool {
        NSString *tag = NSBundle.mainBundle.preferredLocalizations.firstObject;
        return tag ? strdup(tag.UTF8String) : NULL;
    }
}

extern void settingsOpened(uintptr_t handle, int ok);

static void openAppSettings(uintptr_t handle, const char *path) {
    NSURL *url = [NSURL URLWithString:path ? [NSString stringWithUTF8String:path] : UIApplicationOpenSettingsURLString];
    [UIApplication.sharedApplication openURL:url options:@{} completionHandler:^(BOOL ok) { settingsOpened(handle, ok); }];
}
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
)

// iOS relaunches the app after a language change. Read its bundle choice
// directly, never a saved override from the old in-app picker.
func followLanguage(codes []string, speak func(string)) {
	if mygo.App.ChosenLocale() != "" {
		mygo.App.SetLocale("")
	}
	tag := C.preferredLocalization()
	defer C.free(unsafe.Pointer(tag))
	// Match maps Apple's zh-Hans and zh-Hant to our zh-CN and zh-TW.
	code := i18n.Match([]string{C.GoString(tag)}, codes)
	if code == "" {
		code = "en"
	}
	speak(code)
}

func openSettingsLink(link string, failure func()) {
	mygo.RunOnMain(func() {
		var p *C.char
		if link != "" {
			p = C.CString(link)
			defer C.free(unsafe.Pointer(p))
		}
		C.openAppSettings(C.uintptr_t(cgo.NewHandle(failure)), p)
	})
}

//export settingsOpened
func settingsOpened(id C.uintptr_t, ok C.int) {
	h := cgo.Handle(id)
	defer h.Delete()
	if ok == 0 {
		mygo.RunOnMain(h.Value().(func()))
	}
}
