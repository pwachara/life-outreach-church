// This migration loader runs all the app's migrations at startup.
// It is used by the custom PocketBase binary to apply the same
// schema the project expects.

package main

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

// LoadMigrations loads all JS migration files from the pb_migrations
// directory and applies them to the PocketBase app.
func LoadMigrations(app *pocketbase.PocketBase) error {
	entries, err := os.ReadDir("./pb_migrations")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".js") {
			continue
		}

		data, err := ioutil.ReadFile(filepath.Join("./pb_migrations", entry.Name()))
		if err != nil {
			return err
		}

		if err := app.Migrations().Add(string(data)); err != nil {
			return err
		}
	}

	return nil
}
