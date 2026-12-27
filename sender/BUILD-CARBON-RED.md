# Source of libcast.so / libcast2.so in Carbon Red

Based on doubletake, https://github.com/omarroth/doubletake, commit b95fdec6b0579817227f17e1100c00c12c4681a6.
All changes to its files are in changes.patch (already applied here); cmd/carboncast is new.
Licences: LGPL-3.0 (LICENSE) and GPL-3.0 (COPYING.GPL).

    export CGO_ENABLED=0 GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod
    GOOS=android GOARCH=arm64        go build -trimpath -ldflags "-s -w" -o arm64-v8a/libcast.so    ./cmd/carboncast
    GOOS=linux   GOARCH=arm64        go build -trimpath -ldflags "-s -w" -o arm64-v8a/libcast2.so   ./cmd/carboncast
    GOOS=linux   GOARCH=arm GOARM=7  go build -trimpath -ldflags "-s -w" -o armeabi-v7a/libcast.so  ./cmd/carboncast
