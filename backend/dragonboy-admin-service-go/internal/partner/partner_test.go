package partner

import (
	"testing"
)

func TestPagination(t *testing.T) {
	// total=25, 10/page, page=1 → lastPage=3, next=2, prev=-1
	p := pagination(25, 1, 10)
	if p.Total != 25 || p.LastPage != 3 || p.NextPage != 2 || p.PrevPage != -1 || p.CurrentPage != 1 {
		t.Fatalf("page1: %+v", p)
	}
	// page=3 (last) → next=-1, prev=2
	p = pagination(25, 3, 10)
	if p.NextPage != -1 || p.PrevPage != 2 {
		t.Fatalf("page3: %+v", p)
	}
	// total=0 → lastPage=0, next/prev=-1
	p = pagination(0, 1, 10)
	if p.LastPage != 0 || p.NextPage != -1 || p.PrevPage != -1 {
		t.Fatalf("empty: %+v", p)
	}
}

func TestGenerateStrongPassword(t *testing.T) {
	pw := generateStrongPassword(14)
	if len(pw) != 14 {
		t.Fatalf("len=%d want 14: %q", len(pw), pw)
	}
	hasLower, hasUpper, hasDigit, hasSpecial := false, false, false, false
	for _, c := range pw {
		switch {
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= '0' && c <= '9':
			hasDigit = true
		default:
			hasSpecial = true
		}
	}
	if !hasLower || !hasUpper || !hasDigit || !hasSpecial {
		t.Fatalf("missing char class in %q", pw)
	}
}
