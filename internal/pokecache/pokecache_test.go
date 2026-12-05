package pokecache

import (
	"sync"
	"testing"
	"time"
)

func TestNewCache(t *testing.T) {
	expected := Cache{}
	actual := NewCache(time.Hour)

	if len(expected.data) != len(actual.data) {
		t.Errorf("Expected length %v but actual was %v", len(expected.data), len(actual.data))
	}
	if actual.mu == nil {
		t.Errorf("Expected mutex to be initialized but it was nil")
	}
}

func TestAdd(t *testing.T) {
	type inputData struct {
		key string
		val []byte
	}

	cases := []struct {
		c        Cache
		input    []inputData
		expected map[string][]byte
	}{
		{
			// Test adding a single entry to the cache
			c:        NewCache(time.Hour),
			input:    []inputData{{"cat", []byte("dog")}},
			expected: map[string][]byte{"cat": []byte("dog")},
		},
		{
			// Test adding multiple entries to the cache
			c: NewCache(time.Hour),
			input: []inputData{
				{"cat", []byte("dog")},
				{"fish", []byte("shark")},
			},
			expected: map[string][]byte{
				"cat":  []byte("dog"),
				"fish": []byte("shark"),
			},
		},
		{
			// Test updating an existing entry in the cache
			c: NewCache(time.Hour),
			input: []inputData{
				{"cat", []byte("dog")},
				{"cat", []byte("shark")},
			},
			expected: map[string][]byte{
				"cat": []byte("shark"),
			},
		},
	}

	for _, testcase := range cases {
		for _, item := range testcase.input {
			testcase.c.Add(item.key, item.val)
		}

		for key, val := range testcase.expected {
			if testcase.c.data[key].val == nil {
				t.Errorf("Expected key %v but actual was nil;", key)
			}
			if string(testcase.c.data[key].val) != string(val) {
				t.Errorf("Expected value %v but actual was %v;", string(val), string(testcase.c.data[key].val))
			}
		}
		if len(testcase.c.data) != len(testcase.expected) {
			t.Errorf("Expected length %v but actual was %v", len(testcase.expected), len(testcase.c.data))
		}
	}
}

func TestGet(t *testing.T) {
	cases := []struct {
		c        Cache
		input    string
		expected struct {
			val []byte
			ok  bool
		}
	}{
		{
			// Test getting a value that does not exist in the cache
			c:     NewCache(time.Hour),
			input: "cat",
			expected: struct {
				val []byte
				ok  bool
			}{nil, false},
		},
		{
			// Test getting a value that exists in the cache
			c: Cache{
				mu: &sync.Mutex{},
				data: map[string]cacheEntry{
					"cat": {
						createdAt: time.Now(),
						val:       []byte("dog"),
					},
				},
			},
			input: "cat",
			expected: struct {
				val []byte
				ok  bool
			}{[]byte("dog"), true},
		},
	}

	for _, testcase := range cases {
		val, ok := testcase.c.Get(testcase.input)
		if string(val) != string(testcase.expected.val) || ok != testcase.expected.ok {
			t.Errorf("Expected value %v and ok %v but actual was value %v and ok %v", string(testcase.expected.val), testcase.expected.ok, string(val), ok)
		}
	}
}

func TestReapLoop(t *testing.T) {
	cases := []struct {
		c        Cache
		interval time.Duration
		expected map[string][]byte
	}{
		{
			// Test reaping an entry that is older than the interval
			c: Cache{
				mu: &sync.Mutex{},
				data: map[string]cacheEntry{
					"cat": {
						createdAt: time.Now().Add(-20 * time.Millisecond),
						val:       []byte("dog"),
					},
				},
			},
			interval: 10 * time.Millisecond,
			expected: map[string][]byte{},
		},
		{
			// Test not reaping an entry that is newer than the interval
			c: Cache{
				mu: &sync.Mutex{},
				data: map[string]cacheEntry{
					"cat": {
						createdAt: time.Now(),
						val:       []byte("dog"),
					},
				},
			},
			interval: 10 * time.Millisecond,
			expected: map[string][]byte{"cat": []byte("dog")},
		},
	}

	for _, testcase := range cases {
		go testcase.c.reapLoop(testcase.interval)

		for key, val := range testcase.expected {
			if string(testcase.c.data[key].val) != string(val) {
				t.Errorf("Expected value %v but actual was %v;", string(val), string(testcase.c.data[key].val))
			}
			if len(testcase.c.data) != len(testcase.expected) {
				t.Errorf("Expected length %v but actual was %v", len(testcase.expected), len(testcase.c.data))
			}
		}
	}
}
