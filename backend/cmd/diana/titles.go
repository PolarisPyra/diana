package main

// The title modules register their servlets and readers in init().
import (
	_ "github.com/PolarisPyra/diana/internal/titles/chuni"
	_ "github.com/PolarisPyra/diana/internal/titles/chuni/chuniread"
	_ "github.com/PolarisPyra/diana/internal/titles/cm"
	_ "github.com/PolarisPyra/diana/internal/titles/mai2"
	_ "github.com/PolarisPyra/diana/internal/titles/ongeki"
)
