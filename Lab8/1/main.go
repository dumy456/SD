package main

import (
	"bufio"
	"fmt"
	"os"
)

type MsgType int

const (
	ClientRead   MsgType = iota // R1
	ReadReply                   // R2
	ClientWrite                 // W1
	ForwardWrite                // W2
	UpdateBackup                // W3
	AckBackup                   // W4
	WriteDone                   // W5
)

type Message struct {
	Type    MsgType
	From    int
	Value   int
	ReplyCh chan Message
}

func runNode(id int, n int, primaryID int, inCh chan Message, allChans []chan Message) {
	localX := 0

	for msg := range inCh {
		switch msg.Type {
		case ClientRead:
			msg.ReplyCh <- Message{Type: ReadReply, From: id, Value: localX}

		case ClientWrite:
			if id == primaryID {
				handlePrimaryWrite(id, n, msg.Value, &localX, allChans, msg.ReplyCh)
			} else {
				allChans[primaryID] <- Message{
					Type:    ForwardWrite,
					From:    id,
					Value:   msg.Value,
					ReplyCh: msg.ReplyCh,
				}
			}

		case ForwardWrite:
			handlePrimaryWrite(id, n, msg.Value, &localX, allChans, msg.ReplyCh)

		case UpdateBackup:
			localX = msg.Value
			msg.ReplyCh <- Message{Type: AckBackup, From: id}
		}
	}
}

func handlePrimaryWrite(primaryID int, n int, val int, localX *int, allChans []chan Message, clientReplyCh chan Message) {
	*localX = val

	ackCh := make(chan Message, n-1)
	for i := 0; i < n; i++ {
		if i != primaryID {
			allChans[i] <- Message{
				Type:    UpdateBackup,
				From:    primaryID,
				Value:   val,
				ReplyCh: ackCh,
			}
		}
	}

	for i := 0; i < n-1; i++ {
		<-ackCh
	}

	clientReplyCh <- Message{Type: WriteDone, From: primaryID}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	nextInt := func() int {
		scanner.Scan()
		var v int
		fmt.Sscanf(scanner.Text(), "%d", &v)
		return v
	}

	nextStr := func() string {
		scanner.Scan()
		return scanner.Text()
	}

	if !scanner.Scan() {
		return
	}
	var n int
	fmt.Sscanf(scanner.Text(), "%d", &n)
	m := nextInt()

	allChans := make([]chan Message, n)
	for i := 0; i < n; i++ {
		allChans[i] = make(chan Message, 10)
	}

	for i := 0; i < n; i++ {
		go runNode(i, n, 0, allChans[i], allChans)
	}

	clientReply := make(chan Message)

	for step := 0; step < m; step++ {
		op := nextStr()
		if op == "R" {
			id := nextInt()
			allChans[id] <- Message{Type: ClientRead, ReplyCh: clientReply}
			res := <-clientReply
			fmt.Println(res.Value)
		} else if op == "W" {
			id := nextInt()
			val := nextInt()
			allChans[id] <- Message{Type: ClientWrite, Value: val, ReplyCh: clientReply}
			<-clientReply
		}
	}

	for i := 0; i < n; i++ {
		close(allChans[i])
	}
}
