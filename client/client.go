package main

import (
    "fmt"
    // "io"
    "log"
    "github.com/mdlayher/vsock"
)

func main() {
    // 替换成 describe-enclaves 查到的 EnclaveCID
    const cid = 4
    const port = 5005

    conn, err := vsock.Dial(cid, port, nil)
    if err != nil {
        log.Fatalf("dial error: %v", err)
    }
    defer conn.Close()

    conn.Write([]byte("Ping from Host"))
    buf := make([]byte, 1024)
    n, _ := conn.Read(buf)
    fmt.Printf("Host got: %s\n", string(buf[:n]))
}
