package logging

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Message struct {
	Time   time.Time
	Level  string
	Action string
	Meta   map[string]any
}

type AsyncLogger struct {
	ch   chan Message
	wg   sync.WaitGroup
	stop chan struct{}
}

func NewAsyncLogger(buffer int) *AsyncLogger {
	return &AsyncLogger{
		ch:   make(chan Message, buffer),
		stop: make(chan struct{}),
	}
}

func (l *AsyncLogger) Run() {
	l.wg.Add(1)
	defer l.wg.Done()
	enc := jsonEncoder{w: os.Stdout}
	for {
		select {
		case msg := <-l.ch:
			_ = enc.Encode(map[string]any{
				"ts":     msg.Time.Format(time.RFC3339Nano),
				"level":  msg.Level,
				"action": msg.Action,
				"meta":   msg.Meta,
			})
		case <-l.stop:
			for {
				select {
				case msg := <-l.ch:
					_ = enc.Encode(map[string]any{
						"ts":     msg.Time.Format(time.RFC3339Nano),
						"level":  msg.Level,
						"action": msg.Action,
						"meta":   msg.Meta,
					})
				default:
					return
				}
			}
		}
	}
}

func (l *AsyncLogger) Close() {
	close(l.stop)

	l.wg.Wait()
}

func (l *AsyncLogger) Info(action string, meta map[string]any) {
	select {
	case l.ch <- Message{Time: time.Now(), Level: "INFO", Action: action, Meta: meta}:
	default:
		fmt.Fprintln(os.Stderr, "log buffer full: dropping log message")
	}
}

type jsonEncoder struct {
	w *os.File
}

func (e jsonEncoder) Encode(v map[string]any) error {
	first := true
	_, _ = fmt.Fprint(e.w, "{")

	for k, val := range v {
		if !first {
			_, _ = fmt.Fprint(e.w, ",")
		} else {
			first = false
		}
		_, _ = fmt.Fprintf(e.w, "\"%s\":", k)

		switch t := val.(type) {
		case string:
			_, _ = fmt.Fprintf(e.w, "\"%s\"", escapeString(t))
		case map[string]any:
			first2 := true
			_, _ = fmt.Fprint(e.w, "{")
			for k2, v2 := range t {
				if !first2 {
					_, _ = fmt.Fprint(e.w, ",")
				} else {
					first2 = false
				}
				_, _ = fmt.Fprintf(e.w, "\"%s\":\"%v\"", k2, v2)
			}
			_, _ = fmt.Fprint(e.w, "}")
		default:
			_, _ = fmt.Fprintf(e.w, "\"%v\"", t)
		}
	}
	_, _ = fmt.Fprintln(e.w, "}")

	return nil
}

func escapeString(s string) string {
	var s2 string
	for _, r := range s {
		switch r {
		case '"', '\\':
			s2 += "\\" + string(r)
		case '\n':
			s2 += "\\n"
		default:
			s2 += string(r)
		}
	}
	return s2
}
