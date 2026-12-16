package tokenizer

import (
	"encoding/json/v2"
	"os"
	"slices"
	"testing"
)

func TestGolden(t *testing.T) {
	data, err := os.ReadFile("../../tests/o200k_golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Encoding string `json:"encoding"`
		Version  string `json:"tiktoken_version"`
		Cases    []struct {
			Name   string `json:"name"`
			Text   string `json:"text"`
			Tokens []uint `json:"tokens"`
			Count  int    `json:"count"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &golden, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if golden.Encoding != Encoding || golden.Version != "0.14.0" || len(golden.Cases) < 7 {
		t.Fatal("missing reference vectors or wrong encoding")
	}
	for _, tc := range golden.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			got, err := Encode(tc.Text)
			if err != nil || !slices.Equal(got, tc.Tokens) {
				t.Errorf("IDs = %v, %v, want %v", got, err, tc.Tokens)
			}
			n, err := Count(tc.Text)
			if err != nil || n != tc.Count || n != len(got) {
				t.Errorf("count = %d, %v, want %d", n, err, tc.Count)
			}
		})
	}
}
