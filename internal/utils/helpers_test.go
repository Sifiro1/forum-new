package utils

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// ─── ValidatePostData ────────────────────────────────────────────────────────

func TestValidatePostData_Valid(t *testing.T) {
	ok, msg := ValidatePostData("My First Post", "This is valid content for a post.")
	if !ok {
		t.Errorf("expected valid, got error: %s", msg)
	}
}

func TestValidatePostData_EmptyTitle(t *testing.T) {
	ok, msg := ValidatePostData("", "Some content here")
	if ok {
		t.Error("expected invalid for empty title")
	}
	if msg != "Title cannot be empty" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidatePostData_EmptyContent(t *testing.T) {
	ok, msg := ValidatePostData("Valid Title", "")
	if ok {
		t.Error("expected invalid for empty content")
	}
	if msg != "Content cannot be empty" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidatePostData_TitleTooShort(t *testing.T) {
	ok, msg := ValidatePostData("ab", "Valid content here for the post.")
	if ok {
		t.Error("expected invalid for short title")
	}
	if msg != "Title must contain at least 3 characters" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidatePostData_TitleTooLong(t *testing.T) {
	longTitle := strings.Repeat("a", 121)
	ok, msg := ValidatePostData(longTitle, "Valid content here for the post.")
	if ok {
		t.Error("expected invalid for long title")
	}
	if msg != "Title cannot exceed 120 characters" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidatePostData_ContentTooShort(t *testing.T) {
	ok, msg := ValidatePostData("Valid Title", "short")
	if ok {
		t.Error("expected invalid for short content")
	}
	if msg != "Content must contain at least 10 characters" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidatePostData_ContentTooLong(t *testing.T) {
	longContent := strings.Repeat("a", 5001)
	ok, msg := ValidatePostData("Valid Title", longContent)
	if ok {
		t.Error("expected invalid for long content")
	}
	if msg != "Content cannot exceed 5000 characters" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidatePostData_WhitespaceOnly(t *testing.T) {
	ok, _ := ValidatePostData("   ", "Some valid content here.")
	if ok {
		t.Error("expected invalid for whitespace-only title")
	}
}

// ─── ValidateCommentData ─────────────────────────────────────────────────────

func TestValidateCommentData_Valid(t *testing.T) {
	ok, msg := ValidateCommentData("This is a valid comment.")
	if !ok {
		t.Errorf("expected valid, got: %s", msg)
	}
}

func TestValidateCommentData_Empty(t *testing.T) {
	ok, msg := ValidateCommentData("")
	if ok {
		t.Error("expected invalid for empty comment")
	}
	if msg != "Comment content cannot be empty" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidateCommentData_TooLong(t *testing.T) {
	longComment := strings.Repeat("a", 1001)
	ok, msg := ValidateCommentData(longComment)
	if ok {
		t.Error("expected invalid for long comment")
	}
	if msg != "Comment content cannot exceed 1000 characters" {
		t.Errorf("unexpected message: %s", msg)
	}
}

func TestValidateCommentData_WhitespaceOnly(t *testing.T) {
	ok, _ := ValidateCommentData("   ")
	if ok {
		t.Error("expected invalid for whitespace-only comment")
	}
}

// ─── IsForeignKeyConstraintError ─────────────────────────────────────────────

func TestIsForeignKeyConstraintError_True(t *testing.T) {
	err := errors.New("FOREIGN KEY constraint failed")
	if !IsForeignKeyConstraintError(err) {
		t.Error("expected true for foreign key error")
	}
}

func TestIsForeignKeyConstraintError_False(t *testing.T) {
	err := errors.New("some other database error")
	if IsForeignKeyConstraintError(err) {
		t.Error("expected false for non-foreign-key error")
	}
}

func TestIsForeignKeyConstraintError_Nil(t *testing.T) {
	if IsForeignKeyConstraintError(nil) {
		t.Error("expected false for nil error")
	}
}

// ─── contains ────────────────────────────────────────────────────────────────

func TestContains_Found(t *testing.T) {
	if !contains([]int{1, 2, 3}, 2) {
		t.Error("expected true, 2 is in the slice")
	}
}

func TestContains_NotFound(t *testing.T) {
	if contains([]int{1, 2, 3}, 5) {
		t.Error("expected false, 5 is not in the slice")
	}
}

func TestContains_EmptySlice(t *testing.T) {
	if contains([]int{}, 1) {
		t.Error("expected false for empty slice")
	}
}

// ─── add / sub ───────────────────────────────────────────────────────────────

func TestAdd(t *testing.T) {
	if add(3, 4) != 7 {
		t.Error("expected 3 + 4 = 7")
	}
}

func TestSub(t *testing.T) {
	if sub(10, 3) != 7 {
		t.Error("expected 10 - 3 = 7")
	}
}

// ─── truncate ────────────────────────────────────────────────────────────────

func TestTruncate_Short(t *testing.T) {
	result := truncate("hello", 10)
	if result != "hello" {
		t.Errorf("expected 'hello', got '%s'", result)
	}
}

func TestTruncate_Long(t *testing.T) {
	result := truncate("hello world", 5)
	if result != "hello..." {
		t.Errorf("expected 'hello...', got '%s'", result)
	}
}

// ─── initials ────────────────────────────────────────────────────────────────

func TestInitials_Normal(t *testing.T) {
	if initials("alice") != "al" {
		t.Error("expected 'al'")
	}
}

func TestInitials_Short(t *testing.T) {
	if initials("ab") != "ab" {
		t.Error("expected 'ab'")
	}
}

func TestInitials_Empty(t *testing.T) {
	if initials("") != "?" {
		t.Error("expected '?'")
	}
}

// ─── formatTime ──────────────────────────────────────────────────────────────

func TestFormatTime(t *testing.T) {
	t0 := time.Date(2024, 1, 15, 9, 5, 0, 0, time.UTC)
	result := formatTime(t0)
	if result != "2024-01-15 09:05" {
		t.Errorf("unexpected format: %s", result)
	}
}

// ─── IsValidURL ──────────────────────────────────────────────────────────────

func TestIsValidURL_HTTP(t *testing.T) {
	if !IsValidURL("http://example.com") {
		t.Error("expected valid for http URL")
	}
}

func TestIsValidURL_HTTPS(t *testing.T) {
	if !IsValidURL("https://example.com") {
		t.Error("expected valid for https URL")
	}
}

func TestIsValidURL_Empty(t *testing.T) {
	if !IsValidURL("") {
		t.Error("expected valid for empty string (optional field)")
	}
}

func TestIsValidURL_Invalid(t *testing.T) {
	if IsValidURL("ftp://example.com") {
		t.Error("expected invalid for ftp URL")
	}
}
