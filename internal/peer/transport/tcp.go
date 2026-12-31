package transport

import (
	"io"
	"net"
	"strconv"
)


func Connect(ip net.IP, port uint16) (net.Conn, error) {
	address := net.JoinHostPort(
		ip.String(),
		strconv.Itoa(int(port)),
	)
	conn, err := net.Dial("tcp", address)

	if err != nil {
		return nil, err
	}
	return conn, nil
}

func WriteAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data)

		data = data[n:]
		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func ReadAll(conn net.Conn, data []byte) error {
	_, err := io.ReadFull(conn, data)
	return err
}