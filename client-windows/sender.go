package main

import (
	"fmt"
	"net"
)

type Sender struct {
	conn net.Conn
}

func NewSender(addr string) (*Sender, error) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &Sender{conn: c}, nil
}

func (s *Sender) Send(b []byte) error {
	if s == nil || s.conn == nil {
		return fmt.Errorf("sender not initialized")
	}
	_, err := s.conn.Write(b)
	return err
}

func (s *Sender) Close() {
	if s != nil && s.conn != nil {
		s.conn.Close()
	}
}
