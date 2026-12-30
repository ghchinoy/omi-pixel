package main

import (
	"embed"
	"log"
	"sync"

	mcpskills "github.com/ghchinoy/mcpkit/skills"
)

//go:embed skills
var omiSkillsFS embed.FS

var (
	omiSkillRegistryOnce sync.Once
	omiSkillRegistryInst *mcpskills.Registry
	omiSkillRegistryErr  error
)

func omiSkillOptions() *mcpskills.Options {
	return &mcpskills.Options{
		Root:          "skills",
		DirectoryRead: true,
		CacheTTLMs:    300_000,
		CacheScope:    "public",
	}
}

func loadOmiSkillRegistry() (*mcpskills.Registry, error) {
	omiSkillRegistryOnce.Do(func() {
		omiSkillRegistryInst, omiSkillRegistryErr = mcpskills.Load(omiSkillsFS, omiSkillOptions())
		if omiSkillRegistryErr != nil {
			log.Printf("[MCP] Failed to load embedded SEP-2640 Omi-Pixel skills registry: %v", omiSkillRegistryErr)
		}
	})
	return omiSkillRegistryInst, omiSkillRegistryErr
}
