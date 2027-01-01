//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package geoip

import "golang.org/x/text/language"

// LocalizedName defines a localized name.
type LocalizedName map[language.Tag]string

// String gets the default name to use for this
// localized name. This is the name assigned to
// [language.English] or [language.Und].
func (name LocalizedName) String() string {
	locales := []language.Tag{language.English, language.Und}
	for _, locale := range locales {
		s, ok := name[locale]
		if ok {
			return s
		}
	}
	return ""
}

// Name gets localized name for the given locale.
func (name LocalizedName) Name(locale language.Tag) string {
	currentLocale := locale
	for {
		localized, ok := name[currentLocale]
		if ok {
			return localized
		}
		if currentLocale.IsRoot() {
			break
		}
		currentLocale = currentLocale.Parent()
	}
	return name.String()
}
