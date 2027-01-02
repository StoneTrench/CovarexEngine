package reliable

import "testing"

func testWindow(t *testing.T) *Window[int] {
	t.Helper()
	w, err := NewWindow[int](0, 5, 7)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("NewWindow: \n%s", &w)
	return w
}

func check(t *testing.T, w *Window[int], seq, want int, wantFilled bool) {
	t.Helper()
	got, filled, err := w.Get(seq)
	if err != nil || got != want || filled != wantFilled {
		t.Fatalf("Get(%d) = (%d, %t, %v), want (%d, %t)\n%s",
			seq, got, filled, err, want, wantFilled, w)
	}
	t.Logf("Get(%d) = (%d, %t, %v): \n%s", seq, got, filled, err, w)
}

func push(t *testing.T, w *Window[int], values ...int) {
	t.Helper()
	for _, v := range values {
		err := w.Push(v)
		if err != nil {
			t.Fatalf("Push(%d): %v\n%s", v, err, w)
		}
		t.Logf("Push(%d) = (%v): \n%s", v, err, w)
	}
}

func advance(t *testing.T, w *Window[int], shrink bool) {
	t.Helper()
	seq, value, filled := w.Advance(shrink)
	t.Logf("Advance(%t) = (%d, %d, %t): \n%s", shrink, seq, value, filled, w)
}

func TestWindow(t *testing.T) {
	w := testWindow(t)
	push(t, w, 10, 20, 30)

	check(t, w, 0, 10, true)
	check(t, w, 1, 20, true)
	check(t, w, 2, 30, true)

	advance(t, w, true)

	push(t, w, 40)
	check(t, w, 1, 20, true)
	check(t, w, 2, 30, true)
	check(t, w, 3, 40, true)
}

func TestWindowWraparound(t *testing.T) {
	w := testWindow(t)
	push(t, w, 10, 20, 30)

	for _, v := range []int{40, 50, 60, 70, 80, 90} {
		advance(t, w, true)
		push(t, w, v)
	}

	for _, seq := range []int{2, 3, 4, 5} {
		if _, _, err := w.Get(seq); err == nil {
			t.Fatalf("Get(%d) should fail: sequence was invalidated\n%s", seq, &w)
		}
	}

	check(t, w, 6, 70, true)
	check(t, w, 0, 80, true)
	check(t, w, 1, 90, true)
}

func TestWindowClear(t *testing.T) {
	w := testWindow(t)
	push(t, w, 10, 20, 30)

	got, filled, err := w.Clear(1)
	if err != nil || got != 20 || !filled {
		t.Fatalf("Clear(1) = (%d, %t, %v)\n%s", got, filled, err, &w)
	}

	check(t, w, 1, 0, false)
	check(t, w, 0, 10, true)
	check(t, w, 2, 30, true)
}
