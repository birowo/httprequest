package httprequest

import (
	"bytes"
	"errors"
	"math"
	"net/http"
	"sync"
	"time"
)

type (
	Bound struct {
		B, E int
	}
	KV struct {
		K, V []byte
	}
)

var ERR_HDR = errors.New("invalid header")

func Parse(buf []byte, kvs ...*KV) (
	method, path, query, ver, body Bound, incomplete bool,
	contentLength, idx int, err error,
) {
	idx = bytes.IndexByte(buf, ' ')
	if idx == -1 {
		err = ERR_HDR
		return
	}
	method = Bound{0, idx} //http method
	bgn := idx + 1
	idx = bgn + bytes.IndexByte(buf[bgn:], ' ')
	if idx < bgn {
		err = ERR_HDR
		return
	}
	idx_ := bgn + bytes.IndexByte(buf[bgn:idx], '?')
	if idx_ < bgn {
		path = Bound{bgn, idx} //url path
	} else {
		path = Bound{bgn, idx_}      //url path
		query = Bound{idx_ + 1, idx} //url query
	}
	bgn = idx + 1
	idx = bgn + bytes.IndexByte(buf[bgn:], '\n')
	if idx < bgn {
		err = ERR_HDR
		return
	}
	ver = Bound{bgn, idx - 1} //http version
	last := len(kvs) - 1
	bl := len(buf)
	bgn = idx + 1
	for bgn < bl && buf[bgn] != '\r' {
		idx = bgn + bytes.IndexByte(buf[bgn:], ':')
		if idx < bgn {
			err = ERR_HDR
			return
		}
		key := buf[bgn:idx]
		bgn = idx + 1
		idx = bgn + bytes.IndexByte(buf[bgn:], '\n')
		bgn++
		if idx < bgn {
			err = ERR_HDR
			return
		}
		if bytes.Equal(key, []byte("Content-Length")) {
			contentLength = atoi(buf[bgn : idx-1])
		} else {
			for i := last; i > -1; i-- {
				if bytes.Equal(kvs[i].K, key) {
					kvs[i].V = buf[bgn : idx-1]
					kvs[last], kvs[i] = kvs[i], kvs[last]
					last--
					break
				}
			}
		}
		bgn = idx + 1
	}
	bgn += 2
	if bgn == bl {
		println("header only")
		idx = bgn
		return
	}
	if bgn < bl {
		println("with body")
		idx = bgn + contentLength
		if bl < idx {
			incomplete = true
		}
		body = Bound{bgn, idx}
		return
	}
	err = ERR_HDR
	return
}

func atoi(a []byte) (i int) {
	for _, c := range a {
		if c < '0' || c > '9' || i > math.MaxInt32 {
			i = 0
			return
		}
		i *= 10
		i += int(c - '0')
	}
	return
}

const cl = "Content-Length:          0\r\n"

func ContentLength(i int) (a [len(cl)]byte) {
	copy(a[:], cl)
	if i < 1 || i > math.MaxInt32 {
		return
	}
	for j := len(a) - 3; i > 0; j-- {
		a[j] = byte(i%10) + '0'
		i /= 10
	}
	return
}

const (
	dateKey = "Date: "
	dkLen   = len(dateKey)
	htf     = http.TimeFormat
	rn      = "\r\n"
	dateLen = dkLen + len(htf) + len(rn)
)

var (
	date struct {
		sync.RWMutex
		val [dateLen]byte
	}
)

func init() {
	copy(date.val[:], dateKey+htf+rn)
	update()
	go func() {
		for {
			time.Sleep(time.Second)
			update()
		}
	}()
}
func update() {
	date.Lock()
	time.Now().UTC().AppendFormat(
		date.val[dkLen:dkLen], htf,
	)
	date.Unlock()
}
func Date() (ret [dateLen]byte) {
	date.RLock()
	copy(ret[:], date.val[:])
	date.RUnlock()
	return
}

var (
	StatusOK = []byte(
		"HTTP/1.1 200 OK\r\n",
	)
	StatusNotFound = []byte(
		"HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\n\r\n",
	)
	MimeHTML = []byte(
		"Content-Type: text/html; charset=utf-8\r\n",
	)
	MimeJSON = []byte(
		"Content-Type: application/json; charset=utf-8\r\n",
	)
	HeaderKeepAlive = []byte(
		"Connection: Keep-Alive\r\n",
	)
	RN = []byte(rn)
)
