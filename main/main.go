package main

import (
	"fmt"
	"log"
	"time"

	hr "github.com/birowo/httprequest"

	"github.com/panjf2000/gnet/v2"
)

type Server struct {
	gnet.BuiltinEventEngine
	engine gnet.Engine
}

// Called whenever data is received.
func (s *Server) OnTraffic(c gnet.Conn) gnet.Action {
	// Retrieve all currently available bytes.
	buf, err := c.Peek(c.InboundBuffered())
	if err != nil {
		log.Printf("read error: %v", err)
		return gnet.Close
	}
	if len(buf) == 0 {
		return gnet.None
	}
	host := hr.KV{[]byte("Host"), nil}
	connection := hr.KV{[]byte("Connection"), nil}
	userAgent := hr.KV{[]byte("User-Agent"), nil}
	acceptEncoding := hr.KV{
		[]byte("Accept-Encoding"), nil,
	}
	contentType := hr.KV{
		[]byte("Content-Type"), nil,
	}
	method, path, ver, body, incomplete, contentLength, consumed, err := hr.Parse(
		buf,
		&host,
		&connection,
		&userAgent,
		&acceptEncoding,
		&contentType,
	)
	if err != nil {
		log.Println(err)
		return gnet.Close
	}
	if incomplete {
		return gnet.None
	}
	println(
		"method:",
		string(buf[method.Bgn:method.End]),
	)
	println(
		"path:",
		string(buf[path.Bgn:path.End]),
	)
	println(
		"ver:",
		string(buf[ver.Bgn:ver.End]),
	)
	println("Content-Length :", contentLength)
	println(
		string(host.K), ":", string(host.V),
	)
	println(
		string(connection.K),
		":",
		string(connection.V),
	)
	println(
		string(userAgent.K),
		":",
		string(userAgent.V),
	)
	println(
		string(acceptEncoding.K),
		":",
		string(acceptEncoding.V),
	)
	println(
		string(contentType.K),
		":",
		string(contentType.V),
	)
	println(
		"body :", string(buf[body.Bgn:body.End]),
	)
	c.Discard(consumed)
	content := []byte(`[{"a":"A"},{"a":"B"}]`)
	cl := hr.ContentLength(len(content))
	response := [][]byte{
		[]byte("HTTP/1.1"),
		hr.StatusOK,
		hr.DatePtr.Load()[:],
		[]byte(
			"Content-Type: application/json; charset=utf-8\r\n",
		),
		[]byte("Connection: Keep-Alive\r\n"),
		cl[:],
		[]byte("\r\n"),
		content,
	}
	fmt.Printf("%q\n", response)
	c.AsyncWritev(response, nil)
	return gnet.None
}
func main() {
	gnet.Run(
		&Server{},
		"tcp://:8080",
		gnet.WithMulticore(true),
		gnet.WithTCPNoDelay(gnet.TCPNoDelay),
		gnet.WithTCPKeepAlive(60*time.Second),
	)
}
