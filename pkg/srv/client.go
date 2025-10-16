package srv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
)

const MaxConcurentRequests = 100

type ClientSrv struct {
	conn         net.Conn
	seqNum       int16
	sendQueue    chan Request[any]
	recvRawQueue chan string
	finished     chan bool
	cancleCtx    context.Context
	cancle       context.CancelFunc
	wg           sync.WaitGroup
}

func (client *ClientSrv) Initialize(port string) error {
	slog.Info("Initializing tcp connection")
	var err error
	client.conn, err = net.Dial("tcp", port)
	client.seqNum = 0
	client.recvRawQueue = make(chan string)
	client.finished = make(chan bool)
	client.cancleCtx, client.cancle = context.WithCancel(context.Background())
	return err
}

func (client *ClientSrv) Close() {
	client.cancle()
	slog.Info("Awaiting for ClientSrv goroutines to end")
	client.conn.Close()
	client.wg.Wait()
}

func sendRequest[T any](client *ClientSrv, message Request[T]) int16 {
	message.Seq = client.seqNum
	client.seqNum += 1
	client.seqNum %= MaxConcurentRequests

	// client.responses[message.Seq] <- internalResponse{errors.New("Timeout"), nil}
	// client.responses[message.Seq] = make(chan internalResponse)
	res, error := json.Marshal(message)
	if error != nil {
		// BUG(avalanche-pwn): Gracefull handling of this panic
		panic("dupa")
	}
	length := len(res)

	slog.Debug("Sending", "data", res)
	fmt.Fprintf(client.conn, "Content-Length: %d\r\n\r\n%s", length, res)
	return message.Seq
}

func (client *ClientSrv) InitializeDAP() {
	slog.Info("Initializing DAP protocol")
	var req Request[InitializeRequestArguments]
	req.Type = "request"
	req.Command = "initialize"
	req.Arguments.ClientName = "utd"
	req.Arguments.AdapterId = "delve"
	req.Arguments.SupportsVariableType = false
	req.Arguments.SupportsVariablePaging = false
	req.Arguments.SupportsRunInTerminalRequest = false
	req.Arguments.SupportsMemoryReferences = false
	req.Arguments.SupportsProgressReporting = false
	req.Arguments.SupportsInvalidatedEvent = false
	req.Arguments.SupportsMemoryEvent = false
	req.Arguments.SupportsArgsCanBeInterpretedByShell = false
	req.Arguments.SupportsStartDebuggingRequest = false
	req.Arguments.SupportsANSIStyling = false
	sendRequest(client, req)
}

func (client *ClientSrv) Wait() <-chan struct{}{
	return client.cancleCtx.Done()
}

func (client *ClientSrv) reader() {
	defer client.wg.Done()
	for {

		var length int
		_, err := fmt.Fscanf(client.conn, "Content-Length: %d\r\n\r\n", &length)

		// This goes after the Fscanf and before error handling
		// This is because on ClientSrv.Close we close the socket connection
		// and here we silence this error (as it's not important because we're exiting)
		select {
		case <-client.cancleCtx.Done():
			return
		default:
		}

		if err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				slog.Error("Got EOF on read")
				client.cancle()
				return
			}
			slog.Warn("Improper response format", "error", err)
			continue
		}

		slog.Debug("Receiving data", slog.Int("excepted_length", length))

		buffer := make([]byte, length)
		client.conn.Read(buffer)
		client.recvRawQueue <- string(buffer[:])
	}
}

func (client *ClientSrv) recvJson(json string) {
	slog.Debug("Received", slog.String("data", json))
}

func (client *ClientSrv) serveBlocking() {
	defer client.wg.Done()
	client.wg.Add(1)
	go client.reader()
	for {
		select {
		case message := <-client.sendQueue:
			sendRequest(client, message)
		case message := <-client.recvRawQueue:
			client.recvJson(message)
		case <-client.cancleCtx.Done():
			slog.Info("Finishing serving")
			client.cancle()
			return
		}
	}
}

func (client *ClientSrv) Serve() {
	client.wg.Add(1)
	go client.serveBlocking()
}
