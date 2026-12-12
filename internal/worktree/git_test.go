package worktree

import "testing"

func TestLimitedBufferExactLimitIsNotTruncated(t *testing.T) {
	exact := limitedBuffer{limit: 4}
	if _, err := exact.Write([]byte("data")); err != nil || exact.exceeded {
		t.Fatal("output equal to the limit was marked as truncated")
	}
	over := limitedBuffer{limit: 4}
	if _, err := over.Write([]byte("data!")); err != errOutputLimit || !over.exceeded || over.buffer.String() != "data" {
		t.Fatal("output over the limit was not truncated")
	}
}
