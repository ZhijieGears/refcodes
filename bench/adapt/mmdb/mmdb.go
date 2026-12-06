// Package mmdb reads DB-IP's MMDB with oschwald/maxminddb-golang v2.9.1, which maps the file (mmap).
package mmdb

import (
	"net/netip"
	"sync"

	"github.com/oschwald/maxminddb-golang/v2"

	"github.com/ZhijieGears/refcodes/bench/dbip"
)

const Name = "MMDB（oschwald/maxminddb-golang）读 DB-IP 的 MMDB"

func open() *maxminddb.Reader {
	path, err := dbip.MMDB()
	if err != nil {
		panic(err)
	}
	r, err := maxminddb.Open(path)
	if err != nil {
		panic(err)
	}
	return r
}

// country parses the address inside the timed call, as the package candidates find it from the text.
func country(r *maxminddb.Reader, addr string) string {
	a, err := netip.ParseAddr(addr)
	if err != nil {
		panic(err)
	}
	var rec struct {
		Country struct {
			ISOCode string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if err := r.Lookup(a).Decode(&rec); err != nil {
		panic(err)
	}
	return rec.Country.ISOCode
}

// PrepareIPLoad unpacks the MMDB outside the timed call.
func PrepareIPLoad(c map[string]any) any {
	if _, err := dbip.MMDB(); err != nil {
		panic(err)
	}
	return dbip.Addr(c)
}

// IPLoad opens the MMDB, answers one address and unmaps it again.
func IPLoad(in any) any {
	a, _ := in.(string)
	r := open()
	defer func() { _ = r.Close() }()
	return country(r, a)
}

var reader = sync.OnceValue(open)

type lookup struct {
	r    *maxminddb.Reader
	addr string
}

func PrepareIP(c map[string]any) any { return lookup{reader(), dbip.Addr(c)} }

func IP(in any) any {
	l, _ := in.(lookup)
	return country(l.r, l.addr)
}
