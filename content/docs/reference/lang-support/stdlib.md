
---
title: Packages supported by TinyGo
---

The following table shows all Go standard library packages and whether they can be imported by TinyGo. If they can't, you can click the 'no' link to jump to the explanation why the package cannot be compiled.

Note that the fact they can be imported, does not mean that all functions and types in the program can be used. For example, sometimes using some functions or types of the package will still trigger compiler errors.

Test results are for linux/amd64.

Some tests are skipped because they use functionality that TinyGo does not implement. Some packages are also tested with a larger stack than the default. This is the same procedure that the TinyGo CI uses. These are the skipped tests.

  * `TestExtraMethods`
  * `TestParseAndBytesRoundTrip/P256/Generic`
  * `TestAsValidation`
  * `TestUnmarshalNestingLimitSlice`
  * `TestUnmarshalNestingLimitStruct`

Package | Importable | Passes tests
--- | --- | --- |
archive/tar |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
archive/zip |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
bufio |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#bufio)  | 
bytes |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#bytes)  | 
cmp |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
compress/bzip2 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
compress/flate |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
compress/gzip |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
compress/lzw |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
compress/zlib |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
container/heap |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
container/list |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
container/ring |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
context |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#crypto)  | 
crypto/aes |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/cipher |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/des |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/dsa |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/ecdh |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/ecdsa |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/ed25519 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptoed25519)  | 
crypto/elliptic |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/fips140 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/hkdf |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/hmac |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/hpke |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/md5 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/mldsa |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptomldsa)  | 
crypto/mlkem |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/mlkem/mlkemtest |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/pbkdf2 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/rand |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/rc4 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/rsa |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptorsa)  | 
crypto/sha1 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/sha256 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptosha256)  | 
crypto/sha3 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptosha3)  | 
crypto/sha512 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptosha512)  | 
crypto/subtle |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/tls |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
crypto/x509 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#cryptox509)  | 
crypto/x509/pkix |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
database/sql |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#databasesql)  | 
database/sql/driver |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/buildinfo |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/dwarf |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/elf |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/gosym |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/macho |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/pe |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
debug/plan9obj |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
embed |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/ascii85 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/asn1 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/base32 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/base64 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/binary |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/csv |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/gob |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#encodinggob)  | 
encoding/hex |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/json |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#encodingjson)  | 
encoding/json/jsontext |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#encodingjsonjsontext)  | 
encoding/json/v2 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#encodingjsonv2)  | 
encoding/pem |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
encoding/xml |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#encodingxml)  | 
errors |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
expvar |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
flag |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#flag)  | 
fmt |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#fmt)  | 
go/ast |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/build |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#gobuild)  | 
go/build/constraint |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#gobuildconstraint)  | 
go/constant |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/doc |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/doc/comment |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/format |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/importer |  [<span style="color: red">✗</span> no](#goimporter)  |  <span style="color: gray">✗</span> no  | 
go/parser |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#goparser)  | 
go/printer |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#goprinter)  | 
go/scanner |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/token |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
go/types |  [<span style="color: red">✗</span> no](#gotypes)  |  <span style="color: gray">✗</span> no  | 
go/version |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
hash |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
hash/adler32 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
hash/crc32 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
hash/crc64 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
hash/fnv |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
hash/maphash |  [<span style="color: red">✗</span> no](#hashmaphash)  |  <span style="color: gray">✗</span> no  | 
html |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
html/template |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#htmltemplate)  | 
image |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
image/color |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
image/color/palette |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
image/draw |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
image/gif |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
image/jpeg |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
image/png |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
index/suffixarray |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
io |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#io)  | 
io/fs |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
io/ioutil |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
iter |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
log |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#log)  | 
log/slog |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#logslog)  | 
log/syslog |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#logsyslog)  | 
maps |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
math |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
math/big |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#mathbig)  | 
math/bits |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
math/cmplx |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
math/rand |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
math/rand/v2 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
mime |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#mime)  | 
mime/multipart |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
mime/quotedprintable |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/http |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/http/cgi |  [<span style="color: red">✗</span> no](#nethttpcgi)  |  <span style="color: gray">✗</span> no  | 
net/http/cookiejar |  [<span style="color: red">✗</span> no](#nethttpcookiejar)  |  <span style="color: gray">✗</span> no  | 
net/http/fcgi |  [<span style="color: red">✗</span> no](#nethttpfcgi)  |  <span style="color: gray">✗</span> no  | 
net/http/httptest |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/http/httptrace |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/http/httputil |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/http/pprof |  [<span style="color: red">✗</span> no](#nethttppprof)  |  <span style="color: gray">✗</span> no  | 
net/mail |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/netip |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#netnetip)  | 
net/rpc |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#netrpc)  | 
net/rpc/jsonrpc |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/smtp |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#netsmtp)  | 
net/textproto |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
net/url |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
os |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
os/exec |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#osexec)  | 
os/signal |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#ossignal)  | 
os/user |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
path |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
path/filepath |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#pathfilepath)  | 
plugin |  [<span style="color: red">✗</span> no](#plugin)  |  <span style="color: gray">✗</span> no  | 
reflect |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#reflect)  | 
regexp |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#regexp)  | 
regexp/syntax |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
slices |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#slices)  | 
sort |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#sort)  | 
strconv |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#strconv)  | 
strings |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#strings)  | 
structs |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
sync |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
sync/atomic |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
syscall |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#syscall)  | 
testing |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
testing/cryptotest |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
testing/fstest |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
testing/iotest |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
testing/quick |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#testingquick)  | 
testing/slogtest |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#testingslogtest)  | 
testing/synctest |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#testingsynctest)  | 
text/scanner |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
text/tabwriter |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
text/template |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#texttemplate)  | 
text/template/parse |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
time |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#time)  | 
time/tzdata |  [<span style="color: red">✗</span> no](#timetzdata)  |  <span style="color: gray">✗</span> no  | 
unicode |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
unicode/utf16 |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#unicodeutf16)  | 
unicode/utf8 |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
unique |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
unsafe |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
uuid |  <span style="color: green">✔</span> yes  |  <span style="color: green">✔</span> yes  | 
weak |  <span style="color: green">✔</span> yes  |  [<span style="color: red">✗</span> no](#weak)  | 







## bufio



The compiler gave the following error when running the tests for this package:


    FAIL		0.000s
    # bufio_test
    /home/ron/.gvm/go/src/bufio/net_test.go:31:21: undefined: net.ListenUnix
    /home/ron/.gvm/go/src/bufio/net_test.go:70:25: undefined: net.DialUnix






## bytes



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestNewBufferShallow (0.00s)
        allocations occurred while shallow copying
    FAIL
    FAIL	bytes	13.025s


























## crypto



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestPureGoTag (0.05s)
        import "crypto": unknown compiler "tinygo"
    FAIL
    FAIL	crypto	0.144s


















## crypto/ed25519



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAllocations (0.03s)
        expected zero allocations, got 40.0
    FAIL
    FAIL	crypto/ed25519	0.211s


















## crypto/mldsa



The compiler gave the following error when running the tests for this package:


    [...no test output...]
















## crypto/rsa



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAllocations (0.30s)
        expected less than 10 allocations, got 5353.0
    FAIL
    FAIL	crypto/rsa	46.214s








## crypto/sha256



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAllocations (0.00s)
        allocs = 9, want 0
    --- FAIL: TestAllocatonsWithTypeAsserts (0.00s)
        allocs = 5; want = 0
    FAIL
    FAIL	crypto/sha256	0.035s






## crypto/sha3



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAllocations (0.00s)
        --- FAIL: TestAllocations/New (0.00s)
            expected zero allocations, got 4.0
        --- FAIL: TestAllocations/NewSHAKE (0.00s)
            expected zero allocations, got 3.0
        --- FAIL: TestAllocations/Sum (0.00s)
            expected zero allocations, got 3.0
        --- FAIL: TestAllocations/SumSHAKE (0.00s)
            expected zero allocations, got 3.0
    FAIL
    FAIL	crypto/sha3	4.830s






## crypto/sha512



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAllocations (0.00s)
        allocs = 9, want 0
    FAIL
    FAIL	crypto/sha512	0.034s










## crypto/x509



The compiler gave the following error when running the tests for this package:


    [...no test output...]








## database/sql



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestGrabConnAllocs (0.00s)
        Conn.grabConn allocated 1 objects; want 0
    FAIL
    FAIL	database/sql	0.348s






































## encoding/gob



The compiler gave the following error when running the tests for this package:


    FAIL	encoding/gob	3.150s








## encoding/json



The compiler gave the following error when running the tests for this package:


    FAIL	encoding/json	0.131s






## encoding/json/jsontext



The compiler gave the following error when running the tests for this package:


    FAIL	encoding/json/jsontext	0.011s






## encoding/json/v2



The compiler gave the following error when running the tests for this package:


    FAIL	encoding/json/v2	0.010s








## encoding/xml



The compiler gave the following error when running the tests for this package:


    FAIL	encoding/xml	91.196s










## flag



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestDefineAfterSet (0.00s)
        DefineAfterSet
            : expected panic("flag myFlag set at .*/flag_test.go:.* before being defined"), but got panic("flag myFlag set at ?:0 before being defined")
    FAIL
    FAIL	flag	0.009s






## fmt



The compiler gave the following error when running the tests for this package:


    FAIL	fmt	0.039s








## go/build



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestDotSlashImport (0.00s)
        import ".": unknown compiler "tinygo"
    --- FAIL: TestLocalDirectory (0.00s)
        import ".": unknown compiler "tinygo"
    --- FAIL: TestImportCmd (0.00s)
        import "cmd/internal/objfile": unknown compiler "tinygo"
    --- FAIL: TestImportDirNotExist (0.01s)
        --- FAIL: TestImportDirNotExist/GO111MODULE=on (0.01s)
            Import(full, 0) got error: "go/build: go list go/build/doesnotexist: exit status 2\ninvalid value \"tinygo\" for flag -compiler: unknown compiler \"tinygo\"\nusage: go list [-f format] [-json] [-m] [list flags] [build flags] [packages]\nRun 'go help list' for details.\n\n", want "cannot find package" or "is not in std" error
            Import(full, FindOnly) got error: "go/build: go list go/build/doesnotexist: exit status 2\ninvalid value \"tinygo\" for flag -compiler: unknown compiler \"tinygo\"\nusage: go list [-f format] [-json] [-m] [list flags] [build flags] [packages]\nRun 'go help list' for details.\n\n", want "cannot find package" or "is not in std" error
    --- FAIL: TestImportVendor (0.00s)
        cannot find vendored c/d from testdata src/a/b directory: import "c/d": unknown compiler "tinygo"
    --- FAIL: TestImportPackageOutsideModule (0.00s)
        error when importing package when no go.mod is present: got "go/build: go list example.com/p: exit status 2\ninvalid value \"tinygo\" for flag -compiler: unknown compiler \"tinygo\"\nusage: go list [-f format] [-json] [-m] [list flags] [build flags] [packages]\nRun 'go help list' for details.\n\n"; want "go.mod file not found in current directory or any parent directory"
    --- FAIL: TestIssue23594 (0.00s)
    [...more lines following...]






## go/build/constraint



The compiler gave the following error when running the tests for this package:


    FAIL	go/build/constraint	0.010s














## go/importer


This package cannot be imported because the following dependencies cannot be compiled:

  * [go/types](#gotypes)





## go/parser



The compiler gave the following error when running the tests for this package:


    FAIL	go/parser	0.030s






## go/printer



The compiler gave the following error when running the tests for this package:


    FAIL	go/printer	0.065s










## go/types


This package cannot be imported because the following dependencies cannot be compiled:

  * [hash/maphash](#hashmaphash)

















## hash/maphash



The compiler gave the following error when this package was imported:


    # internal/runtime/maps
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:298:39: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:305:40: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:327:25: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:336:42: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:346:26: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:350:32: undefined: abi.MapGroupSlots
    /home/ron/.gvm/go/src/internal/runtime/maps/group.go:362:32: undefined: abi.MapGroupSlots
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:283:21: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:290:17: undefined: abi.MapGroupSlots
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:312:32: undefined: abi.MapGroupSlots
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:422:28: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:426:35: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:445:38: undefined: abi.MapType
    /home/ron/.gvm/go/src/internal/runtime/maps/map.go:465:40: undefined: abi.MapType
    [...more lines following...]








## html/template



The compiler gave the following error when running the tests for this package:


    FAIL	html/template	0.073s






















## io



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestMultiWriterSingleChainFlatten (0.00s)
        multiWriter did not flatten chained multiWriters: expected writeDepth 12, got 4
    --- FAIL: TestMultiReaderFlatten (0.00s)
        multiReader did not flatten chained multiReaders: expected readDepth 3, got 1
    --- FAIL: TestMultiReaderFreesExhaustedReaders (5.00s)
        timeout waiting for collection of buf1
    FAIL
    FAIL	io	5.037s












## log



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAll (0.00s)
        log output should match "^.*/[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "???:0: hello 23 world"
        log output should match "^.*/[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "???:0: hello 23 world"
        log output should match "^[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "???:0: hello 23 world"
        log output should match "^[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "???:0: hello 23 world"
        log output should match "^[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "???:0: hello 23 world"
        log output should match "^[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "???:0: hello 23 world"
        log output should match "^XXX[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] .*/[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "XXX2026/12/01 21:30:01.019702 ???:0: hello 23 world"
        log output should match "^XXX[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] .*/[A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "XXX2026/12/01 21:30:01.019788 ???:0: hello 23 world"
        log output should match "^XXX[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] [A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "XXX2026/12/01 21:30:01.019824 ???:0: hello 23 world"
        log output should match "^XXX[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] [A-Za-z0-9_\\-]+\\.go:(67|69): hello 23 world$" is "XXX2026/12/01 21:30:01.019853 ???:0: hello 23 world"
        log output should match "^[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] .*/[A-Za-z0-9_\\-]+\\.go:(67|69): XXXhello 23 world$" is "2026/12/01 21:30:01.019879 ???:0: XXXhello 23 world"
        log output should match "^[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] .*/[A-Za-z0-9_\\-]+\\.go:(67|69): XXXhello 23 world$" is "2026/12/01 21:30:01.019964 ???:0: XXXhello 23 world"
        log output should match "^[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] [A-Za-z0-9_\\-]+\\.go:(67|69): XXXhello 23 world$" is "2026/12/01 21:30:01.019990 ???:0: XXXhello 23 world"
        log output should match "^[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]\\.[0-9][0-9][0-9][0-9][0-9][0-9] [A-Za-z0-9_\\-]+\\.go:(67|69): XXXhello 23 world$" is "2026/12/01 21:30:01.020011 ???:0: XXXhello 23 world"
    [...more lines following...]






## log/slog



The compiler gave the following error when running the tests for this package:


    panic: runtime.Caller failed
    FAIL	log/slog	0.001s






## log/syslog



The compiler gave the following error when running the tests for this package:


    FAIL		0.000s
    # log/syslog
    /home/ron/.gvm/go/src/log/syslog/syslog_test.go:35:21: oe.Temporary undefined (type *net.OpError has no field or method Temporary)










## math/big



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestNewIntAllocs (0.00s)
        x.Add(x, NewInt(0)), wanted 0 allocations, got 1.000000
        x.Add(x, NewInt(7)), wanted 0 allocations, got 2.000000
        x.Add(x, NewInt(-7)), wanted 0 allocations, got 2.000000
        x.Add(x, NewInt(1073741824)), wanted 0 allocations, got 2.000000
        x.Add(x, NewInt(-1073741824)), wanted 0 allocations, got 2.000000
        x.Add(x, NewInt(1125899906842624)), wanted 0 allocations, got 2.000000
        x.Add(x, NewInt(-1125899906842624)), wanted 0 allocations, got 2.000000
    FAIL
    FAIL	math/big	8.937s














## mime



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestLookupMallocs (0.02s)
        allocs = 5; want 0
    FAIL
    FAIL	mime	0.026s














## net/http/cgi



The compiler gave the following error when this package was imported:


    ../../../../../tmp/tinygo-test-3498287157/main.go:2:8: package net/http/cgi is not in std (/home/ron/.cache/tinygo/goroot-ac4f0084e2fed2eb2cb6bb93494f8ddc08217e608aab461aa4c7231e26c274a0/src/net/http/cgi)






## net/http/cookiejar



The compiler gave the following error when this package was imported:


    ../../../../../tmp/tinygo-test-1676042533/main.go:2:8: package net/http/cookiejar is not in std (/home/ron/.cache/tinygo/goroot-ac4f0084e2fed2eb2cb6bb93494f8ddc08217e608aab461aa4c7231e26c274a0/src/net/http/cookiejar)






## net/http/fcgi


This package cannot be imported because the following dependencies cannot be compiled:

  * [net/http/cgi](#nethttpcgi)











## net/http/pprof



The compiler gave the following error when this package was imported:


    # net/http/pprof
    /home/ron/Development/tinygo/tinygo-122/src/net/http/pprof/pprof.go:378:18: undefined: goexperiment.GoroutineLeakProfile








## net/netip



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestNoAllocs (0.01s)
        --- FAIL: TestNoAllocs/Addr.IsGlobalUnicast (0.00s)
            allocs = 1; want 0
        --- FAIL: TestNoAllocs/Addr.IsInterfaceLocalMulticast (0.00s)
            allocs = 1; want 0
        --- FAIL: TestNoAllocs/Addr.IsLinkLocalMulticast (0.00s)
            allocs = 1; want 0
        --- FAIL: TestNoAllocs/Addr.IsLinkLocalUnicast (0.00s)
            allocs = 1; want 0
        --- FAIL: TestNoAllocs/Addr.IsPrivate (0.00s)
            allocs = 1; want 0
    --- FAIL: TestAddrStringAllocs (0.02s)
        --- FAIL: TestAddrStringAllocs/ipv6 (0.01s)
            allocs=28, want 1
        --- FAIL: TestAddrStringAllocs/ipv6+zone (0.00s)
    [...more lines following...]






## net/rpc



The compiler gave the following error when running the tests for this package:


    2026/12/01 21:37:15 Test RPC server listening on 127.0.0.1:0
    2026/12/01 21:37:15 Test HTTP RPC server listening on 127.0.0.1:0
    2026/12/01 21:37:15 NewServer test RPC server listening on 127.0.0.1:0
    2026/12/01 21:37:15 rpc.Register: type ReplyNotPointer has no exported methods of suitable type
    2026/12/01 21:37:15 rpc.Register: type ArgNotPublic has no exported methods of suitable type
    2026/12/01 21:37:15 rpc.Register: type ReplyNotPublic has no exported methods of suitable type
    2026/12/01 21:37:15 rpc.Register: type NeedsPtrType has no exported methods of suitable type (hint: pass a pointer to value of that type)
    2026/12/01 21:37:15 rpc.Serve: accept:bad file descriptor
    --- FAIL: TestGobError (0.00s)
        expected `reading body unexpected EOF', got connection refused
    --- FAIL: TestRPC (0.00s)
        dialing connection refused
    --- FAIL: TestHTTP (0.00s)
        dialing connection refused
    --- FAIL: TestBuiltinTypes (0.00s)
    [...more lines following...]








## net/smtp



The compiler gave the following error when running the tests for this package:


    FAIL		0.000s
    # net/smtp
    /home/ron/.gvm/go/src/net/smtp/smtp_test.go:622:19: undefined: tls.X509KeyPair
    /home/ron/.gvm/go/src/net/smtp/smtp_test.go:629:17: undefined: tls.Listen
    /home/ron/.gvm/go/src/net/smtp/smtp_test.go:631:17: undefined: tls.Listen
    /home/ron/.gvm/go/src/net/smtp/smtp_test.go:1040:29: cs.HandshakeComplete undefined (type tls.ConnectionState has no field or method HandshakeComplete)
    /home/ron/.gvm/go/src/net/smtp/smtp_test.go:1080:24: undefined: tls.X509KeyPair












## os/exec



The compiler gave the following error when running the tests for this package:


    FAIL		0.000s
    # os/exec_test
    /home/ron/.gvm/go/src/os/exec/exec_test.go:260:17: undefined: net.FileListener
    /home/ron/.gvm/go/src/os/exec/exec_test.go:704:34: ln.(*net.TCPListener).File undefined (type *net.TCPListener has no field or method File)
    /home/ron/.gvm/go/src/os/exec/exec_test.go:709:18: undefined: net.FileListener
    /home/ron/.gvm/go/src/os/exec/exec_test.go:720:5: ts.StartTLS undefined (type *httptest.Server has no field or method StartTLS)
    /home/ron/.gvm/go/src/os/exec/exec_test.go:809:35: ln.(*net.TCPListener).File undefined (type *net.TCPListener has no field or method File)






## os/signal



The compiler gave the following error when running the tests for this package:


    FAIL		0.000s
    # internal/testpty
    warning: future releases of the clang compiler will prefer GCC installations containing libstdc++ include directories; '/../lib/gcc/x86_64-linux-gnu/13' would be chosen over '/../lib/gcc/x86_64-linux-gnu/14'
    warning: future releases of the clang compiler will prefer GCC installations containing libstdc++ include directories; '/../lib/gcc/x86_64-linux-gnu/13' would be chosen over '/../lib/gcc/x86_64-linux-gnu/14'
    warning: future releases of the clang compiler will prefer GCC installations containing libstdc++ include directories; '/../lib/gcc/x86_64-linux-gnu/13' would be chosen over '/../lib/gcc/x86_64-linux-gnu/14'










## path/filepath



The compiler gave the following error when running the tests for this package:


    FAIL	path/filepath	0.002s






## plugin



The compiler gave the following error when this package was imported:


    # plugin
    warning: future releases of the clang compiler will prefer GCC installations containing libstdc++ include directories; '/../lib/gcc/x86_64-linux-gnu/13' would be chosen over '/../lib/gcc/x86_64-linux-gnu/14'
    warning: future releases of the clang compiler will prefer GCC installations containing libstdc++ include directories; '/../lib/gcc/x86_64-linux-gnu/13' would be chosen over '/../lib/gcc/x86_64-linux-gnu/14'
    warning: future releases of the clang compiler will prefer GCC installations containing libstdc++ include directories; '/../lib/gcc/x86_64-linux-gnu/13' would be chosen over '/../lib/gcc/x86_64-linux-gnu/14'






## reflect



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestMapIterSet (0.00s)
        wanted 0 alloc, got 48
    FAIL
    FAIL	reflect	0.358s






## regexp



The compiler gave the following error when running the tests for this package:


    FAIL	regexp	0.422s








## slices



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestInsert (0.00s)
        too many allocations inserting 50 elements: got 61, want less than 25
    --- FAIL: TestGrow (0.00s)
        Grow should allocate once when given insufficient capacity; allocated 2 times
    --- FAIL: TestConcat (0.00s)
        Concat([[1]]) allocated 2 times; want 1
        Concat([[1] [2]]) allocated 2 times; want 1
        Concat([[1] [] [2]]) allocated 2 times; want 1
    FAIL
    FAIL	slices	0.140s






## sort



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestSearchWrappersDontAlloc (0.00s)
        expected no allocs for runSearchWrappers, got 18
    FAIL
    FAIL	sort	0.320s






## strconv



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestCountMallocs (3.58s)
        AppendFloat(localBuf[:0], 1.23, 'g', 5, 64): 1 allocs, want <=0
    --- FAIL: TestAllocationsFromBytes (0.00s)
        --- FAIL: TestAllocationsFromBytes/Atoi (0.00s)
            got 1 allocs, want 0 allocs
        --- FAIL: TestAllocationsFromBytes/ParseBool (0.00s)
            got 1 allocs, want 0 allocs
        --- FAIL: TestAllocationsFromBytes/ParseInt (0.00s)
            got 1 allocs, want 0 allocs
        --- FAIL: TestAllocationsFromBytes/ParseUint (0.00s)
            got 1 allocs, want 0 allocs
        --- FAIL: TestAllocationsFromBytes/ParseFloat (0.00s)
            got 1 allocs, want 0 allocs
        --- FAIL: TestAllocationsFromBytes/ParseComplex (0.00s)
            got 1 allocs, want 0 allocs
    [...more lines following...]






## strings



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestBuilderGrow (0.01s)
        growLen=0: got 1 allocs during Write; want 0
        growLen=100: got 2 allocs during Write; want 1
        growLen=1000: got 2 allocs during Write; want 1
        growLen=10000: got 2 allocs during Write; want 1
        growLen=100000: got 2 allocs during Write; want 1
    --- FAIL: TestBuilderAllocs (0.00s)
        Builder allocs = 2; want 1
    --- FAIL: TestBuilderGrowSizeclasses (0.00s)
        unexpected amount of allocations: 3, want: 1
    --- FAIL: TestIndexRune (0.00s)
        expected no allocations, got 1.000000
    --- FAIL: TestReplace (0.00s)
        Replace("hello", "l", "L", -1) allocates 2.00 objects
        Replace("radar", "r", "<r>", -1) allocates 2.00 objects
    [...more lines following...]












## syscall



The compiler gave the following error when running the tests for this package:


    FAIL		0.000s
    # syscall_test
    /home/ron/.gvm/go/src/syscall/creds_test.go:53:19: undefined: net.FileConn
    /home/ron/.gvm/go/src/syscall/creds_test.go:60:19: undefined: net.FileConn
    /home/ron/.gvm/go/src/syscall/syscall_unix_test.go:183:16: undefined: net.FileConn
    /home/ron/.gvm/go/src/syscall/syscall_unix_test.go:242:18: undefined: net.FileConn
    /home/ron/.gvm/go/src/syscall/syscall_unix_test.go:272:21: uc.WriteMsgUnix undefined (type *net.UnixConn has no field or method WriteMsgUnix)














## testing/quick



The compiler gave the following error when running the tests for this package:


    FAIL	testing/quick	0.020s






## testing/slogtest



The compiler gave the following error when running the tests for this package:


    panic: runtime.Caller failed
    FAIL	testing/slogtest	0.001s






## testing/synctest



The compiler gave the following error when running the tests for this package:


    panic: deadlock: all goroutines in bubble are blocked
    FAIL	testing/synctest	0.173s










## text/template



The compiler gave the following error when running the tests for this package:


    FAIL	text/template	0.013s








## time



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestTimerGC (6.03s)
        --- FAIL: TestTimerGC/After (1.00s)
            After did not get GC'ed: 40000 allocations
            after a sleep: 40012 allocations
        --- FAIL: TestTimerGC/Tick (1.00s)
            Tick did not get GC'ed: 40000 allocations
            after a sleep: 40012 allocations
        --- FAIL: TestTimerGC/NewTimer (1.00s)
            NewTimer did not get GC'ed: 40000 allocations
            after a sleep: 40011 allocations
        --- FAIL: TestTimerGC/NewTicker (1.00s)
            NewTicker did not get GC'ed: 40000 allocations
            after a sleep: 40011 allocations
        --- FAIL: TestTimerGC/NewTimerStop (1.01s)
            NewTimerStop did not get GC'ed: 30001 allocations
    [...more lines following...]






## time/tzdata



The compiler gave the following error when this package was imported:


    /home/ron/Development/tinygo/tinygo-122/src/runtime/runtime.go:25: linker could not find symbol time.registerLoadFromEmbeddedTZData








## unicode/utf16



The compiler gave the following error when running the tests for this package:


    --- FAIL: TestAllocationsDecode (0.00s)
        Decode allocated 1 times
        Decode allocated 1 times
        Decode allocated 1 times
        Decode allocated 1 times
    FAIL
    FAIL	unicode/utf16	0.002s














## weak



The compiler gave the following error when running the tests for this package:


    [...no test output...]





