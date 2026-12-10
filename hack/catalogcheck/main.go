// Command catalogcheck validates and indexes the FaberOps Catalog v2.
//
// It checks every manifest against the real faberops.dev/v1beta1 OpenAPI and
// CEL schemas, enforces the Playbook safety contract and the five mandatory
// eval kinds, scans for secrets and prose hygiene, and keeps index.json in sync.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: catalogcheck <validate|build|stamp-fixtures|build-index|list-evals> [--root DIR] [--crds DIR] [--check-index] [--json]")
		return 2
	}
	cmd := args[0]
	fs := flag.NewFlagSet("catalogcheck "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "Catalog repository root")
	crds := fs.String("crds", "", "Directory with the 7 faberops.dev/v1beta1 CRDs (default <root>/schemas/crds)")
	checkIdx := fs.Bool("check-index", false, "Fail when committed index.json differs from a rebuild")
	asJSON := fs.Bool("json", false, "Print issues as JSON")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	crdDir := *crds
	if crdDir == "" {
		crdDir = filepath.Join(*root, "schemas", "crds")
	}
	ctx := context.Background()

	switch cmd {
	case "validate", "build", "stamp-fixtures", "build-index":
		if cmd == "build" || cmd == "stamp-fixtures" {
			cat, _, err := Validate(ctx, *root, crdDir)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if err := writeFixturesDigests(cat); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
		}
		if cmd == "build" || cmd == "build-index" {
			// Reload so the index hashes the current pack files.
			cat, _, err := Validate(ctx, *root, crdDir)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if err := writeIndex(cat, time.Now()); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
		}
		cat, rep, err := Validate(ctx, *root, crdDir)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if *checkIdx || cmd == "build" || cmd == "build-index" {
			checkIndex(cat, rep)
		} else {
			checkIndexBuildable(cat, rep)
		}
		if *asJSON {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rep.Issues)
		} else {
			for _, i := range rep.Issues {
				fmt.Fprintln(stdout, i.String())
			}
		}
		counts := map[string]int{}
		for _, p := range cat.Packs {
			counts[p.Category]++
		}
		if len(rep.Issues) > 0 {
			fmt.Fprintf(stderr, "catalogcheck: %d issue(s) across %d packs\n", len(rep.Issues), len(cat.Packs))
			return 1
		}
		fmt.Fprintf(stderr, "catalogcheck: OK, %d packs (%d playbooks, %d connectors, %d signatures, %d validators)\n",
			len(cat.Packs), counts["playbooks"], counts["connectors"], counts["signatures"], counts["validators"])
		return 0
	case "list-evals":
		entries, err := os.ReadDir(filepath.Join(*root, "playbooks"))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for _, e := range entries {
			if e.IsDir() {
				fmt.Fprintln(stdout, filepath.Join("playbooks", e.Name(), "evals"))
			}
		}
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", cmd)
		return 2
	}
}
