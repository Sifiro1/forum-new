package utils

import (
	"testing"
	"time"
)

func TestValidatePostData(t *testing.T) {
	tests := []struct {
		title    string
		content  string
		expected bool
		message  string
	}{
		{"Valid Post", "This is a valid post with enough content to pass validation", true, ""},
		{"", "Content", false, "Title cannot be empty"},
		{"Title", "", false, "Content cannot be empty"},
		{"AB", "Content", false, "Title must contain at least 3 characters"},
		{"Valid Title", "Short", false, "Content must contain at least 10 characters"},
	}

	for _, test := range tests {
		valid, msg := ValidatePostData(test.title, test.content)
		if valid != test.expected {
			t.Errorf("ValidatePostData(%s, %s) = %v, want %v", test.title, test.content, valid, test.expected)
		}
		if test.message != "" && msg != test.message {
			t.Errorf("ValidatePostData(%s, %s) message = %s, want %s", test.title, test.content, msg, test.message)
		}
	}
}

func TestValidateCommentData(t *testing.T) {
	tests := []struct {
		content  string
		expected bool
		message  string
	}{
		{"Valid comment", true, ""},
		{"", false, "Comment content cannot be empty"},
		{"A", true, ""},
	}

	for _, test := range tests {
		valid, msg := ValidateCommentData(test.content)
		if valid != test.expected {
			t.Errorf("ValidateCommentData(%s) = %v, want %v", test.content, valid, test.expected)
		}
		if test.message != "" && msg != test.message {
			t.Errorf("ValidateCommentData(%s) message = %s, want %s", test.content, msg, test.message)
		}
	}
}

func TestFormatTime(t *testing.T) {
	testTime := time.Date(2023, 12, 25, 15, 30, 0, 0, time.UTC)
	expected := "2023-12-25 15:30"
	result := formatTime(testTime)
	if result != expected {
		t.Errorf("formatTime() = %s, want %s", result, expected)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		length   int
		expected string
	}{
		{"Hello World", 5, "Hello..."},
		{"Short", 10, "Short"},
		{"", 5, ""},
	}

	for _, test := range tests {
		result := truncate(test.input, test.length)
		if result != test.expected {
			t.Errorf("truncate(%s, %d) = %s, want %s", test.input, test.length, result, test.expected)
		}
	}
}

func TestInitials(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "?"},
		{"A", "A"},
		{"AB", "AB"},
		{"ABC", "AB"},
		{"John Doe", "Jo"},
	}

	for _, test := range tests {
		result := initials(test.input)
		if result != test.expected {
			t.Errorf("initials(%s) = %s, want %s", test.input, result, test.expected)
		}
	}
}

func TestContains(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}

	if !contains(slice, 3) {
		t.Errorf("contains should return true for item 3")
	}

	if contains(slice, 6) {
		t.Errorf("contains should return false for item 6")
	}
}
