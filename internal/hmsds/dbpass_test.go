// MIT License
//
// (C) Copyright 2026 OpenCUBE
//
// Permission is hereby granted, free of charge, to any person obtaining a
// copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included
// in all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
// THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
// OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
// ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
// OTHER DEALINGS IN THE SOFTWARE.

package hmsds

import "testing"

func TestDBPassRequired(t *testing.T) {
	for opts, want := range map[string]bool{
		"":                true,
		"sslmode=require": true,
		"sslmode=verify-full sslcert=/c/tls.crt sslkey=/c/tls.key": false,
	} {
		if got := DBPassRequired(opts); got != want {
			t.Errorf("DBPassRequired(%q) = %v, want %v", opts, got, want)
		}
	}
	dsn := GenDsnHMSDB_PB("smd", "smd", "", "db", "sslcert=/c/tls.crt", 5432)
	if dsn != "dbname=smd user=smd host=db port=5432 sslcert=/c/tls.crt" {
		t.Errorf("DSN without password = %q", dsn)
	}
}
