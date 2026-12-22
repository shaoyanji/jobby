package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"

	"github.com/shaoyanji/jobby/internal/i18n"
	"github.com/shaoyanji/jobby/internal/resume"
)

// cmdTick runs one idempotent pipeline check over the resume and translation
// cache. It never rewrites a file whose content is already up to date, so a
// second run over unchanged inputs produces changed=false and leaves the cache
// byte-identical.
func cmdTick(args []string) error {
	var (
		c      common
		dryRun bool
	)
	fs := flag.NewFlagSet("tick", flag.ContinueOnError)
	c.bind(fs)
	fs.BoolVar(&dryRun, "dry-run", false, "report pending work without writing")
	if err := fs.Parse(args); err != nil {
		return err
	}

	res, err := runTick(c.resumeFile(), c.cacheFile(), dryRun)
	if err != nil {
		return err
	}
	fmt.Printf("tick: strings=%d missing=%d changed=%t cache_sha256=%s\n",
		res.Strings, res.Missing, res.Changed, res.CacheSHA256)
	return nil
}

type tickResult struct {
	Strings     int
	Missing     int
	Changed     bool
	CacheSHA256 string
}

func runTick(resumePath, cachePath string, dryRun bool) (tickResult, error) {
	doc, err := resume.Load(resumePath)
	if err != nil {
		return tickResult{}, err
	}
	cache, err := i18n.Load(cachePath)
	if err != nil {
		return tickResult{}, err
	}

	beforeBytes, readErr := os.ReadFile(cachePath)
	if readErr != nil && !os.IsNotExist(readErr) {
		return tickResult{}, readErr
	}
	beforeHash := sha256Hex(beforeBytes)

	refs := doc.Refs()
	stats := cache.StatsFor(refs)

	// Ensure the cache file is materialized only if it does not yet exist
	// and dry-run is off; when already present and unchanged, touch nothing.
	changed := false
	afterHash := beforeHash
	if !dryRun && os.IsNotExist(readErr) {
		if saveErr := cache.SaveAs(cachePath); saveErr != nil {
			return tickResult{}, saveErr
		}
		afterBytes, err2 := os.ReadFile(cachePath)
		if err2 != nil {
			return tickResult{}, err2
		}
		afterHash = sha256Hex(afterBytes)
		changed = afterHash != beforeHash
	}

	return tickResult{
		Strings:     len(refs),
		Missing:     stats.Missing,
		Changed:     changed,
		CacheSHA256: afterHash,
	}, nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:16])
}
