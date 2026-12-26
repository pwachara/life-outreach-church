// Package server is the app-level customization of PocketBase for
// life-outreach-church. It provides:
//
// 1. A PocketBase main entry point that includes the app's migrations
//    and the server-side image processing hook.
// 2. A Go image processor that validates, resizes, converts, and stores
//    uploaded banner and event images as WebP.
//
// The custom binary is built with 'go build' and replaces the stock
// pocketbase.exe for this app.
package server
