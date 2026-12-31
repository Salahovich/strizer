// Package door lets another program that was started on this computer talk to the
// Strizer that is running. Browsers and AI agents start such a program: it is
// Strizer itself, which passes on what they ask.
//
// It is a socket in a folder of the person and no port, so no website and no
// other computer can reach it.
package door

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"
)

const (
	// Strizer has this long to start.
	startTime = 15 * time.Second
	// A question is there at once, and so is somebody to take the answer.
	passTime = 10 * time.Second
	// Most is how long a question or an answer can be.
	Most = 16 << 20
)

// ErrShut means that Strizer does not run.
var ErrShut = errors.New("Strizer is not running.")

// Door is where questions come in.
type Door struct {
	Path string
	// Start runs Strizer in the tray. Without it, nobody answers while Strizer does not run.
	Start func() error
}

// Ask waits for the answer until the context ends.
func Ask[Question, Answer any](ctx context.Context, d Door, question Question) (answer Answer, err error) {
	conn, err := d.dial(ctx)
	if err != nil {
		return answer, err
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
	if d.Start != nil {
		allowForeground()
	}
	if err = Write(conn, question); err == nil {
		err = Read(conn, Most, &answer)
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return answer, err
}

func (d Door) dial(ctx context.Context) (net.Conn, error) {
	conn, err := net.Dial("unix", d.Path)
	if err == nil {
		return conn, nil
	}
	if d.Start == nil {
		return nil, ErrShut
	}
	if err := d.Start(); err != nil {
		return nil, err
	}
	for limit := time.Now().Add(startTime); err != nil; conn, err = net.Dial("unix", d.Path) {
		if time.Now().After(limit) {
			return nil, err
		}
		select {
		case <-time.After(100 * time.Millisecond):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return conn, nil
}

// Listen answers questions until the result is closed. The context of an answer
// ends when nobody waits for it any more.
func Listen[Question, Answer any](path string, answer func(context.Context, Question) Answer) (io.Closer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// It is still there when Strizer did not end well. Only one Strizer runs at a time.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if err != nil {
				log.Println("could not listen to other programs:", err)
				time.Sleep(time.Second)
				continue
			}
			go serve(conn, answer)
		}
	}()
	return listener, nil
}

func serve[Question, Answer any](conn net.Conn, answer func(context.Context, Question) Answer) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(passTime))
	var question Question
	if Read(conn, Most, &question) != nil {
		return
	}
	_ = conn.SetDeadline(time.Time{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		// Nothing more comes, so this only ends when the other side is gone.
		_, _ = conn.Read(make([]byte, 1))
		cancel()
	}()
	result := answer(ctx, question)
	_ = conn.SetWriteDeadline(time.Now().Add(passTime))
	_ = Write(conn, result)
}

// Read and Write use the format of the browsers: the length in four bytes, then JSON.
func Read(from io.Reader, most uint32, into any) error {
	var length uint32
	if err := binary.Read(from, binary.LittleEndian, &length); err != nil {
		return err
	}
	if length > most {
		return errors.New("the message is too long")
	}
	text := make([]byte, length)
	if _, err := io.ReadFull(from, text); err != nil {
		return err
	}
	return json.Unmarshal(text, into)
}

func Write(to io.Writer, message any) error {
	text, err := json.Marshal(message)
	if err != nil {
		return err
	}
	_, err = to.Write(append(binary.LittleEndian.AppendUint32(nil, uint32(len(text))), text...))
	return err
}
