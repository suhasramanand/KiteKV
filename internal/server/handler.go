package server

import (
	"bufio"
	"errors"
	"io"
	"net"
	"time"

	"kitek/internal/metrics"
	"kitek/internal/protocol"
	"kitek/internal/store"
)

func handleConn(
	conn net.Conn,
	readTimeout, writeTimeout time.Duration,
	st *store.Store,
	mc *metrics.Counters,
) {
	defer conn.Close()
	if mc != nil {
		mc.ActiveHandlers.Add(1)
		defer mc.ActiveHandlers.Add(-1)
	}
	br := bufio.NewReader(conn)
	bw := bufio.NewWriter(conn)

	for {
		if readTimeout > 0 {
			_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
		}
		cmdStart := time.Now()
		args, err := protocol.ReadArrayOfBulkStrings(br)
		if err != nil {
			if mc != nil && !errors.Is(err, io.EOF) {
				if errors.Is(err, protocol.ErrProtocol) {
					mc.Errors.Add(1)
				}
			}
			return
		}
		if mc != nil {
			mc.CommandsProcessed.Add(1)
			if len(args) > 0 {
				mc.IncCommand(string(args[0]))
			}
		}
		if writeTimeout > 0 {
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		}
		if err := st.Handle(args, bw); err != nil {
			if mc != nil {
				mc.Errors.Add(1)
			}
			return
		}
		if mc != nil {
			mc.ObserveCommandLatency(time.Since(cmdStart))
		}
	}
}
