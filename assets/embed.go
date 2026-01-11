package assets

import "embed"

// Locales embeds the language files
//
//go:embed locales/*.json
var Locales embed.FS

// Templates embeds template files (optional)
// Uncomment if you have a templates folder
//
// //go:embed templates/*
// var Templates embed.FS

// Static embeds static files (optional)
// Uncomment if you have a static folder
//
// //go:embed static/*
// var Static embed.FS
