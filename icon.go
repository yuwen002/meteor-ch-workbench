package main

import (
	"fyne.io/fyne/v2"
)

const appIconSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256"><rect x="8" y="8" width="240" height="240" rx="52" ry="52" fill="#172A4A"/><rect x="8" y="8" width="240" height="240" rx="52" ry="52" fill="none" stroke="#3FD6FF" stroke-opacity="0.35" stroke-width="6"/><path d="M150 28 L74 142 L120 142 L98 228 L184 108 L136 108 Z" fill="#3FD6FF"/><ellipse cx="52" cy="52" rx="10" ry="10" fill="#3FD6FF" fill-opacity="0.85"/><ellipse cx="204" cy="196" rx="8" ry="8" fill="#3FD6FF" fill-opacity="0.6"/><ellipse cx="196" cy="40" rx="6" ry="6" fill="#3FD6FF" fill-opacity="0.45"/></svg>`

var appIcon fyne.Resource = fyne.NewStaticResource("appicon.svg", []byte(appIconSVG))
