package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestTail(t *testing.T) {
	in := []string{"1", "2", "3", "4", "5"}
	if got := Tail(in, 2); !reflect.DeepEqual(got, []string{"4", "5"}) {
		t.Errorf("got %v", got)
	}
}

func TestTailAll(t *testing.T) {
	in := []string{"1", "2"}
	if got := Tail(in, 0); !reflect.DeepEqual(got, in) {
		t.Errorf("n<=0 should return all: %v", got)
	}
	if got := Tail(in, 99); !reflect.DeepEqual(got, in) {
		t.Errorf("n>len should return all: %v", got)
	}
}

func TestTailReader(t *testing.T) {
	in := strings.NewReader("a\nb\nc\nd\ne\n")
	var sb strings.Builder
	if err := TailReader(in, &sb, 3); err != nil {
		t.Fatal(err)
	}
	if sb.String() != "c\nd\ne\n" {
		t.Errorf("got %q", sb.String())
	}
}

func TestTailReaderAll(t *testing.T) {
	in := strings.NewReader("a\nb\nc\n")
	var sb strings.Builder
	if err := TailReader(in, &sb, 0); err != nil {
		t.Fatal(err)
	}
	if sb.String() != "a\nb\nc\n" {
		t.Errorf("got %q", sb.String())
	}
}
