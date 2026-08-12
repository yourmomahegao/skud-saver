package utils

import (
	"fmt"
	"time"
)

const (
	colorReset       = "\x1b[0m"
	colorLightPurple = "\x1b[38;5;183m"
	colorLightPink   = "\x1b[38;5;218m"
	colorGray        = "\x1b[38;5;245m"
)

func PrintSkudSaverLogo() {
	fmt.Printf(
		`%s                                                                                       
 ▄▄▄▄▄▄▄ ▄▄▄   ▄▄▄ ▄▄▄  ▄▄▄ ▄▄▄▄▄▄      ▄▄▄▄▄▄▄   ▄▄▄▄   ▄▄▄▄  ▄▄▄▄  ▄▄▄▄▄▄▄ ▄▄▄▄▄▄▄   
█████▀▀▀ ███ ▄███▀ ███  ███ ███▀▀██▄   █████▀▀▀ ▄██▀▀██▄ ▀███  ███▀ ███▀▀▀▀▀ ███▀▀███▄ 
 ▀████▄  ███████   ███  ███ ███  ███    ▀████▄  ███  ███  ███  ███  ███▄▄    ███▄▄███▀ 
   ▀████ ███▀███▄  ███▄▄███ ███  ███      ▀████ ███▀▀███  ███▄▄███  ███      ███▀▀██▄  
███████▀ ███  ▀███ ▀██████▀ ██████▀    ███████▀ ███  ███   ▀████▀   ▀███████ ███  ▀███ 
                                                                                       
                                                                                       %s`+"\n\r",
		colorLightPurple, colorReset,
	)
}

func BeatifulLog(tag string, format string, args ...any) {
	fmt.Printf(
		"%s[%sskud-saver%s] [%s%s%s] %s%s%s\n\r",
		colorReset, colorLightPurple, colorReset,
		colorLightPink, tag, colorReset,
		colorReset, fmt.Sprintf(format, args...), colorReset,
	)
}

func StripTimezone(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}
