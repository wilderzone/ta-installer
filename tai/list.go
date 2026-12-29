package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"text/tabwriter"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/format"
	"wilderzone.org/tai/internal/protocol"
)

// tableHeadingRule produces a horizontal rule with a length matching the given string.
func tableHeadingRule(length string) string {
	var rule strings.Builder
	for range len(length) {
		rule.WriteString("-")
	}
	return rule.String()
}

// tableLeftPad pads the start of a given string with spaces until it reaches the specified length.
func tableLeftPad(s string, length int) string {
	var pad strings.Builder
	for range length - len(s) {
		pad.WriteString(" ")
	}
	pad.WriteString(s)
	return pad.String()
}

// Handle the "list" command.
func List(ctx context.Context, console *Console, arguments arguments) error {
	if arguments.silent {
		return nil
	}

	var manifest Manifest
	var err error

	if len(arguments.path) != 0 {
		// List manifest assets in the specified directory.
		manifest, err = readManifest(console, arguments.path)
		if errors.Is(err, fs.ErrNotExist) {
			console.Log(protocol.INSTALL_NOT_FOUND)
			return nil
		}
		if err != nil {
			return userErrorf(err, "The installation at %s has a manifest that couldn't be read.", arguments.path)
		}
	} else if len(arguments.repo) != 0 {
		// List manifest assets in the specified repo.
		manifest, err = getManifest(ctx, console, arguments.repo)
		if err != nil {
			// An abandoned request says nothing about whether the repository is actually there.
			if err := ctx.Err(); err != nil {
				return err
			}
			console.Log(protocol.REPO_NOT_FOUND)
			return nil
		}
	}

	// Filter the manifest's assets based on the provided include/exclude arguments.
	manifest.Assets = assets.FilterAssets(manifest.Assets, arguments.include, arguments.exclude)

	// Output the manifest's contents.
	if arguments.machine {
		data, err := json.Marshal(manifest)
		if err != nil {
			console.Log(protocol.READING_MANIFEST_FAILED, err.Error())
		}
		console.Log(protocol.MANIFEST_CONTENTS, string(data))
	} else {
		fmt.Printf("Version: v%d\n", manifest.Version)
		w := tabwriter.NewWriter(os.Stdout, 1, 1, 3, ' ', 0)
		packedSizeTotal := uint64(0)
		unpackedSizeTotal := uint64(0)
		for _, asset := range manifest.Assets {
			packedSizeTotal += asset.PackedSize
			unpackedSizeTotal += asset.UnpackedSize
		}
		packedSizeHeading := fmt.Sprintf("Packed (%s)", format.Size(packedSizeTotal))
		unpackedSizeHeading := fmt.Sprintf("Unpacked (%s)", format.Size(unpackedSizeTotal))
		fmt.Fprintf(w, "Name\tType\tFiles\t%s\t%s\tRequires\t\n", packedSizeHeading, unpackedSizeHeading)
		fmt.Fprintf(w, "----\t----\t-----\t%s\t%s\t--------\t\n", tableHeadingRule(packedSizeHeading), tableHeadingRule(unpackedSizeHeading))
		for _, asset := range manifest.Assets {
			packedSize := format.Size(asset.PackedSize)
			unpackedSize := format.Size(asset.UnpackedSize)
			fmt.Fprintf(w, "%s\t%s\t%5d\t%s\t%s\t%s\t\n",
				asset.Name,
				asset.Type,
				len(asset.Files),
				tableLeftPad(packedSize, len(packedSizeHeading)),
				tableLeftPad(unpackedSize, len(unpackedSizeHeading)),
				strings.Join(asset.Dependencies, ", "),
			)
		}
		w.Flush()
	}

	return nil
}
