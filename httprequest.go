package httprequest

import (
	"bytes"
	"errors"
)

type (
	Bound struct {
		Bgn, End int
	}
	KV struct {
		K, V []byte
	}
)

var ERR_HDR = errors.New("invalid header")

func Parse(buf []byte, kvs ...*KV) (
	method, path, ver, body Bound,
	incomplete bool,
	contentLength, idx int,
	err error,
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
	path = Bound{bgn, idx} //url path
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
		if bytes.Equal(
			key, []byte("Content-Length"),
		) {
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
		idx = bgn
		return
	}
	if bgn < bl {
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
		if c < '0' || c > '9' {
			i = 0
			return
		}
		i *= 10
		i += int(c - '0')
	}
	return
}
