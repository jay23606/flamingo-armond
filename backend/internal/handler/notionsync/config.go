package notionsync

import (
	"os"
	"strings"

	"github.com/rotisserie/eris"
)

type EnvConfig struct {
	NotionToken   string
	HandlerConfig Config
}

// Use a fixed order to avoid nondeterministic map iteration.
var varOrder = []string{
	"NOTION_TOKEN",
	"NOTION_PAGE_IDS",
	"NOTION_MASTER_CARDGROUP_NAME",
	"NOTION_SYNC_TOKEN",
}

func OptionalConfigFromEnv() (cfg EnvConfig, missing []string, err error) {
	vals := make(map[string]string, len(varOrder))
	for _, key := range varOrder {
		v := strings.TrimSpace(os.Getenv(key))
		vals[key] = v
		if v == "" {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		return EnvConfig{}, missing, nil
	}

	pageIDs := splitCSV(vals["NOTION_PAGE_IDS"])
	if len(pageIDs) == 0 {
		return EnvConfig{}, nil, eris.New("notionsync: NOTION_PAGE_IDS must contain at least one page id")
	}

	return EnvConfig{
		NotionToken: vals["NOTION_TOKEN"],
		HandlerConfig: Config{
			Token:               vals["NOTION_SYNC_TOKEN"],
			PageIDs:             pageIDs,
			MasterCardgroupName: vals["NOTION_MASTER_CARDGROUP_NAME"],
		},
	}, nil, nil
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
