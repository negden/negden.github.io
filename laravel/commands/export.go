package commands

import (
	"context"
	"flag"
	"fmt"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/view"
	"negden.website/resources"
	"negden.website/routes"
	"os"
	"path/filepath"
)

type Export struct{ output string }

func (*Export) Name() string { return "site:export" }
func (*Export) Description() string {
	return "Render Negden views and copy only public assets for GitHub Pages"
}
func (e *Export) Flags(flags *flag.FlagSet) {
	flags.StringVar(&e.output, "output", "..", "Destination for the static website")
}
func (e *Export) Run(ctx context.Context, c *console.Console) error {
	files := make(map[string][]byte)
	for _, page := range routes.Pages() {
		html, err := view.Render(ctx, page.View, page)
		if err != nil {
			return fmt.Errorf("render %s: %w", page.Filename, err)
		}
		files[page.Filename] = html
	}
	for _, name := range resources.Assets {
		data, err := os.ReadFile(filepath.Join(config.From(ctx).App.PublicPath(), name))
		if err != nil {
			return fmt.Errorf("read asset %s: %w", name, err)
		}
		files[name] = data
	}
	files[".nojekyll"] = []byte{}
	if err := os.MkdirAll(e.output, 0755); err != nil {
		return err
	}
	// Only the named outputs are replaced; source files and unrelated content are preserved.
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(e.output, name), data, 0644); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	c.Successf("Exported %d static files to %s", len(files), e.output)
	return nil
}
