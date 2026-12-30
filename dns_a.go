package snapshot

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"golang.org/x/net/dns/dnsmessage"
	"io"
	"net"
	"net/netip"
	"strings"
	"time"
)

// Query the approved resolver directly. System hosts entries must never satisfy this check.
func queryA(ctx context.Context, addr netip.AddrPort, name dnsmessage.Name) Outcome {
	var id [2]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Unknown
	}
	q := dnsmessage.Question{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}
	m := dnsmessage.Message{Header: dnsmessage.Header{ID: binary.BigEndian.Uint16(id[:]), RecursionDesired: true}, Questions: []dnsmessage.Question{q}}
	wire, err := m.Pack()
	if err != nil {
		return Unknown
	}
	for _, network := range []string{"udp", "tcp"} {
		reply, err := exchangeDNS(ctx, network, addr, wire)
		if err != nil {
			return Failed
		}
		var p dnsmessage.Parser
		h, err := p.Start(reply)
		if err != nil || !h.Response || h.ID != m.ID || h.OpCode != 0 || h.RCode != dnsmessage.RCodeSuccess {
			return Failed
		}
		questions, err := p.AllQuestions()
		if err != nil || len(questions) != 1 || questions[0] != q {
			return Failed
		}
		if h.Truncated {
			continue
		}
		answers, err := p.AllAnswers()
		if err != nil {
			return Failed
		}
		// Only accept the queried owner or a bounded alias chain in this response.
		owner := q.Name.String()
		for range 9 {
			next := ""
			for _, a := range answers {
				if a.Header.Class != dnsmessage.ClassINET || !strings.EqualFold(a.Header.Name.String(), owner) {
					continue
				}
				switch v := a.Body.(type) {
				case *dnsmessage.AResource:
					return Healthy
				case *dnsmessage.CNAMEResource:
					next = v.CNAME.String()
				}
			}
			if next == "" {
				break
			}
			owner = next
		}
		return Failed
	}
	return Failed
}

func exchangeDNS(ctx context.Context, network string, addr netip.AddrPort, query []byte) ([]byte, error) {
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, addr.String())
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(5 * time.Second)
	}
	if err = conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	if network == "tcp" {
		query = append(binary.BigEndian.AppendUint16(nil, uint16(len(query))), query...)
	}
	if _, err = conn.Write(query); err != nil {
		return nil, err
	}
	if network == "udp" {
		buf := make([]byte, 65535)
		n, err := conn.Read(buf)
		return buf[:n], err
	}
	var size uint16
	if err = binary.Read(conn, binary.BigEndian, &size); err != nil {
		return nil, err
	}
	buf := make([]byte, size)
	_, err = io.ReadFull(conn, buf)
	return buf, err
}
