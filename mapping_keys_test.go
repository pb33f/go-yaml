// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/go-yaml/plugin/mergekey"
)

func manyKeys(count int) string {
	var keys strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&keys, "key%d: %d\n", i, i)
	}
	return keys.String()
}

// The keys of a mapping are checked in one way when there are few and in
// another when there are many. Both have to say the same.
func TestDuplicateKeysAmongManyKeys(t *testing.T) {
	const base = "a: &a {x: 1}\nb: &b {y: 2}\n"
	for name, tc := range map[string]struct {
		text    string
		options []yaml.Option
	}{
		"none":                  {text: "c: 1\n"},
		"repeated":              {text: "c: 1\nd: 2\nc: 3\n"},
		"two repeated":          {text: "c: 1\nd: 2\nd: 3\nc: 4\n"},
		"repeats allowed":       {text: "c: 1\nc: 3\n", options: []yaml.Option{yaml.WithUniqueKeys(false)}},
		"merge and string":      {text: "<<: *a\n\"<<\": 3\n"},
		"two merges":            {text: "<<: *a\n<<: *b\n"},
		"two merges, combined":  {text: "<<: *a\n<<: *b\n", options: []yaml.Option{yaml.WithPlugin(mergekey.New(mergekey.WithMultiple("combine")))}},
		"two merges, disabled":  {text: "<<: *a\n<<: *b\n", options: []yaml.Option{yaml.WithPlugin(mergekey.New(mergekey.WithDisable(true)))}},
		"only merges are wrong": {text: "c: 1\nc: 2\n<<: *a\n<<: *b\n", options: []yaml.Option{yaml.WithUniqueKeys(false), yaml.WithPlugin(mergekey.New(mergekey.WithMultiple("error")))}},
	} {
		t.Run(name, func(t *testing.T) {
			said := func(more string) (string, map[string]any) {
				var got map[string]any
				err := yaml.Load([]byte(base+tc.text+more), &got, tc.options...)
				if err != nil {
					return err.Error(), nil
				}
				for key := range got {
					if strings.HasPrefix(key, "key") {
						delete(got, key)
					}
				}
				return "", got
			}
			few, fewGot := said("")
			many, manyGot := said(manyKeys(100))
			if few != many {
				t.Errorf("few keys: %q\nmany keys: %q", few, many)
			}
			if fmt.Sprint(fewGot) != fmt.Sprint(manyGot) {
				t.Errorf("few keys: %v\nmany keys: %v", fewGot, manyGot)
			}
		})
	}
}

// This took 27 seconds when each key was compared with every other. The
// repeats are reported once each: with every pair there would be billions.
func TestManyMappingKeysTakeNoTime(t *testing.T) {
	started := time.Now()
	var got map[string]any
	if err := yaml.Unmarshal([]byte(manyKeys(100_000)), &got); err != nil || len(got) != 100_000 {
		t.Fatal(len(got), err)
	}
	if err := yaml.Unmarshal([]byte(strings.Repeat("a: 1\n", 20_000)), &got); err == nil {
		t.Fatal("the repeated keys were accepted")
	}
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("it took %s", took)
	}
}

// Every pair of equal keys is an error, and a megabyte of small mappings came
// to gigabytes of them.
func TestRepeatedKeyErrorsAreLimited(t *testing.T) {
	for _, count := range []int{32, 33} {
		mapping := "{" + strings.Repeat("a: 1, ", count) + "}, "
		var got []map[string]int
		err := yaml.Unmarshal([]byte("["+strings.Repeat(mapping, 1000)+"{a: 1}]"), &got)
		if err == nil {
			t.Fatal("the repeated keys were accepted")
		}
		if said := strings.Count(err.Error(), "already defined"); said < 1000 || said > 2000 {
			t.Errorf("%d keys: %d errors", count, said)
		}
	}
}
