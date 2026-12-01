package config

import (
	"log"
	"regexp"
)

// handlerPatterns holds handler patterns compiled once at Init, so that they are not compiled again
// for every request.
type handlerPatterns struct {
	configured bool
	compiled   []*regexp.Regexp
}

// compileHandlerPatterns logs and skips invalid patterns. A list made only of invalid patterns still
// counts as configured: it matches nothing, as opposed to an empty list, which means "no restriction"
// for target handlers.
func compileHandlerPatterns(kind string, patterns *[]string) handlerPatterns {
	if nil == patterns {
		return handlerPatterns{}
	}
	handlers := handlerPatterns{configured: len(*patterns) > 0}
	for _, pattern := range *patterns {
		re, err := regexp.Compile(pattern)
		if nil != err {
			log.Printf("can't compile %s handler pattern '%s': %v", kind, pattern, err)
			continue
		}
		handlers.compiled = append(handlers.compiled, re)
	}
	return handlers
}

func (h handlerPatterns) match(url string) bool {
	for _, re := range h.compiled {
		if re.MatchString(url) {
			return true
		}
	}
	return false
}

// IsExcludedHandler tells whether the URL matches any of the exclude handlers.
func (p *Provider) IsExcludedHandler(url string) bool {
	return p.excludeHandlers.match(url)
}

// IsTargetHandler tells whether the URL matches any of the target handlers. Every URL is a target if
// no target handlers are configured.
func (p *Provider) IsTargetHandler(url string) bool {
	return !p.targetHandlers.configured || p.targetHandlers.match(url)
}

// IsTargetOneOffTokenHandler tells whether the URL matches any of the one-off token target handlers.
// Every URL is a target if no one-off token target handlers are configured.
func (p *Provider) IsTargetOneOffTokenHandler(url string) bool {
	return !p.targetOneOffTokenHandlers.configured || p.targetOneOffTokenHandlers.match(url)
}
