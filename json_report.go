package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
)

func writeJSONReport(pages map[string]PageData, filename string) error {
	// sort pages keys
	keys := slices.Collect(maps.Keys(pages))
	sort.Strings(keys)

	sortedPages := make([]PageData, len(keys))
	for i, k := range keys {
		sortedPages[i] = pages[k]
	}

	data, err := json.MarshalIndent(sortedPages, "", " ")
	if err != nil {
		return fmt.Errorf("failed to encode result to json: %s", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write on file: %s", err)
	}

	return nil
}