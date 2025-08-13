package logging

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestAsyncLogger(t *testing.T) {
	var buf bytes.Buffer

	logger := &AsyncLogger{
		ch:   make(chan Message, 10),
		stop: make(chan struct{}),
	}

	go func() {
		logger.wg.Add(1)
		defer logger.wg.Done()
		for {
			select {
			case msg := <-logger.ch:
				buf.WriteString(msg.Action + "\n")
			case <-logger.stop:
				for {
					select {
					case msg := <-logger.ch:
						buf.WriteString(msg.Action + "\n")
					default:
						return
					}
				}
			}
		}
	}()
	
	logger.Info("hello", nil)
	logger.Info("world", nil)

	time.Sleep(10 * time.Millisecond)

	logger.Close()

	out := buf.String()
	if !strings.Contains(out, "hello") || !strings.Contains(out, "world") {
		t.Fatal("logs missing:", out)
	}
}

func TestAsyncLoggerBufferFull(t *testing.T) {
	logger := NewAsyncLogger(2)
	go logger.Run()

	for i := 0; i < 100; i++ {
		logger.Info("msg", nil)
	}

	logger.Close()
}
