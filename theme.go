package main

import "golang.org/x/sys/windows/registry"

type color struct{ r, g, b byte }

type palette struct {
	up, down color
	unit     color
	label    color
	value    color
	warn     color
	warnHigh color
	rule     color
	light    bool
}

func systemPalette() palette {
	if systemUsesLightTheme() {
		return palette{
			up:       color{24, 116, 82},
			down:     color{28, 104, 164},
			unit:     color{126, 140, 152},
			label:    color{104, 116, 128},
			value:    color{48, 56, 64},
			warn:     color{166, 112, 36},
			warnHigh: color{176, 78, 36},
			rule:     color{158, 174, 186},
			light:    true,
		}
	}
	return palette{
		up:       color{126, 196, 158},
		down:     color{142, 186, 230},
		unit:     color{164, 176, 188},
		label:    color{196, 206, 214},
		value:    color{230, 236, 240},
		warn:     color{224, 176, 92},
		warnHigh: color{236, 154, 96},
		rule:     color{120, 132, 144},
	}
}

func systemUsesLightTheme() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("SystemUsesLightTheme")
	if err != nil {
		return true
	}
	return v != 0
}
