package pokecache

import (
	"testing"
)

func TestNewCache(t *testing.T) {
	expected := Cache{}
	actual := NewCache()

	if len(expected.data) != len(actual.data) {
		t.Errorf("Expected length %v but actual was %v", len(expected.data), len(actual.data))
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
			c:        NewCache(),
			input:    []inputData{{"cat", []byte("dog")}},
			expected: map[string][]byte{"cat": []byte("dog")},
		},
		{
			c: NewCache(),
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
			c: NewCache(),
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
			if testcase.c.data[key] == nil {
				t.Errorf("Expected key %v but actual was nil;", key)
			}
			if string(testcase.c.data[key]) != string(val) {
				t.Errorf("Expected value %v but actual was %v;", string(val), string(testcase.c.data[key]))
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
			c:     NewCache(),
			input: "cat",
			expected: struct {
				val []byte
				ok  bool
			}{nil, false},
		},
		{
			c: Cache{
				data: map[string][]byte{
					"cat": []byte("dog"),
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
