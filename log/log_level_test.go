package log

import "testing"

func TestConcurrentLogLevel(t *testing.T) {
	defer SetLevel(Level())
	SetLevel(INFO)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			SetLevel(WARNING)
			SetLevel(INFO)
		}
	}()
	for range 1000 {
		if level := Level(); level != INFO && level != WARNING {
			t.Errorf("unexpected level %v", level)
		}
		print(Event{LogLevel: DEBUG})
	}
	<-done
}

func TestSingLogMessageIsLiteral(t *testing.T) {
	sub := Subscribe()
	defer UnSubscribe(sub)
	const message = "progress 100% done"
	SingLogger.Info(message)
	if event := <-sub; event.Payload != message {
		t.Fatalf("unexpected log message %q", event.Payload)
	}
}
