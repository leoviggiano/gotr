package scanner

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScan(t *testing.T) {
	testJSON := []byte(`
	{
		"value": "ok",
		"test": {
			"test1-2": {
				"value": "ok",
				"test3": {
					"value": "ok"
				}
			}
		},
		"test2": {
			"value": "ok",
			"test3": {
				"value": "ok",
				"singular": "ok"
			}
		}
	}`)

	expected := []string{
		"value",
		"test.test1-2.value",
		"test.test1-2.test3.value",
		"test2.value",
		"test2.test3",
		"test2.test3.value",
	}

	t.Run("success", func(t *testing.T) {
		var currentJSON map[string]any
		err := json.Unmarshal(testJSON, &currentJSON)
		require.NoError(t, err)

		paths, err := Scan(currentJSON)
		require.NoError(t, err)
		require.ElementsMatch(t, expected, paths)
	})
}

func TestScan_CountKeysMatchExactly(t *testing.T) {
	testJSON := []byte(`
	{
		"items": {
			"cannoneer": {
				"name": "Cannoneer",
				"text": "Fires a cannon"
			},
			"nonelemental": {
				"name": "Nonelemental"
			},
			"pluralist": {
				"name": "Pluralist"
			},
			"singularity": {
				"name": "Singularity",
				"shards": {
					"description": "Shards of the singularity",
					"singular": "{{.Count}} shard",
					"plural": "{{.Count}} shards",
					"none": "no shards"
				}
			}
		}
	}`)

	expected := []string{
		"items.cannoneer.name",
		"items.cannoneer.text",
		"items.nonelemental.name",
		"items.pluralist.name",
		"items.singularity.name",
		"items.singularity.shards",
		"items.singularity.shards.description",
	}

	var currentJSON map[string]any
	err := json.Unmarshal(testJSON, &currentJSON)
	require.NoError(t, err)

	paths, err := Scan(currentJSON)
	require.NoError(t, err)
	require.ElementsMatch(t, expected, paths)
}
