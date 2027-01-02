//go:build !ios

package mobile

import "github.com/egoist/mygo"

func followLanguage(_ []string, speak func(string)) {
	speak(mygo.App.Locale())
	mygo.App.OnLocaleChanged(speak)
}

func openSettingsLink(_ string, failure func()) { failure() }
