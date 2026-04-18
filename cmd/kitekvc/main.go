// Kitekv-cli is a minimal Redis-protocol client for demos and smoke tests.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"kitek/internal/protocol"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:6379", "kitekvd TCP address")
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: kitekvc [-addr host:port] <ping|get|set> [args...]")
		os.Exit(2)
	}
	cmd := strings.ToLower(args[0])
	switch cmd {
	case "ping":
		if err := oneShot(*addr, "PING"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "get":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: kitekvc get <key>")
			os.Exit(2)
		}
		if err := oneShot(*addr, "GET", args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "set":
		if len(args) != 3 {
			fmt.Fprintln(os.Stderr, "usage: kitekvc set <key> <value>")
			os.Exit(2)
		}
		if err := oneShot(*addr, "SET", args[1], args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		os.Exit(2)
	}
}

func oneShot(addr string, parts ...string) error {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer c.Close()
	br := bufio.NewReader(c)
	bw := bufio.NewWriter(c)
	args := make([][]byte, len(parts))
	for i := range parts {
		args[i] = []byte(parts[i])
	}
	if _, err := bw.Write(protocol.EncodeArrayOfBulkStrings(args)); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	line, err := br.ReadString('\n')
	if err != nil {
		return err
	}
	fmt.Print(line)
	lineTrim := strings.TrimSuffix(line, "\r\n")
	if strings.HasPrefix(lineTrim, "$") && lineTrim != "$-1" {
		n, err := strconv.Atoi(strings.TrimPrefix(lineTrim, "$"))
		if err != nil || n < 0 {
			return fmt.Errorf("bad bulk header %q", lineTrim)
		}
		buf := make([]byte, n+2)
		if _, err := br.Read(buf); err != nil {
			return err
		}
		if _, err := os.Stdout.Write(buf[:n]); err != nil {
			return err
		}
		fmt.Println()
	}
	return nil
}
