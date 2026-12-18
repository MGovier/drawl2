package ai

import (
	"errors"
	"testing"
	"time"
)

func TestBudget_DailyLimit(t *testing.T) {
	now := time.Unix(0, 0)
	b := newBudget(2, 24*time.Hour, 4)
	b.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		release, err := b.acquire()
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		release()
	}
	if _, err := b.acquire(); !errors.Is(err, errBudgetExhausted) {
		t.Fatalf("third call: err = %v, want errBudgetExhausted", err)
	}
	now = now.Add(24 * time.Hour)
	if _, err := b.acquire(); err != nil {
		t.Fatalf("after window: %v", err)
	}
}

func TestBudget_NoKeyMeansNoCalls(t *testing.T) {
	if _, ok := NewHandler("", 10).(*noopHandler); !ok {
		t.Error("handler without a key should never call OpenAI")
	}
}

func TestBudget_ExhaustedHandlerSkipsRequest(t *testing.T) {
	h := NewHandler("test-key", 1).(*Handler)
	h.budget.used = 1
	h.budget.windowStart = time.Now()
	// With the budget spent these return before any HTTP request is made.
	if _, err := h.DrawPrompt("cat", nil); !errors.Is(err, errBudgetExhausted) {
		t.Errorf("DrawPrompt err = %v, want errBudgetExhausted", err)
	}
	if _, err := h.GuessDrawing(encodePNG(t, 10, 10), nil); !errors.Is(err, errBudgetExhausted) {
		t.Errorf("GuessDrawing err = %v, want errBudgetExhausted", err)
	}
}
