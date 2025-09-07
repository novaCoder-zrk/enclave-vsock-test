package main


import (
    "fmt"
    "io"
    "log"
    "github.com/mdlayher/vsock"
)

func main() {
    const port = 5005

    // 监听所有 CID 的 vsock 端口
    l, err := vsock.Listen(port, nil)
    if err != nil {
        log.Fatalf("listen error: %v", err)
    }
    defer l.Close()

    fmt.Printf("Enclave listening on vsock port %d...\n", port)

    for {
        conn, err := l.Accept()
        if err != nil {
            log.Fatalf("accept error: %v", err)
        }
        go func(c io.ReadWriteCloser) {
            defer c.Close()
            buf := make([]byte, 1024)
            n, _ := c.Read(buf)
            fmt.Printf("Enclave got: %s\n", string(buf[:n]))
            c.Write([]byte("Hello from Enclave"))
        }(conn)
    }
}
