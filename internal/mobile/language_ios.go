package mobile

/*
#cgo CFLAGS: -x objective-c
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

static void openAppSettings(void) {
    NSURL *url = [NSURL URLWithString:UIApplicationOpenSettingsURLString];
    [UIApplication.sharedApplication openURL:url options:@{} completionHandler:nil];
}
*/
import "C"

import (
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

func openLanguageSettings() {
	mygo.RunOnMain(func() { C.openAppSettings() })
}
