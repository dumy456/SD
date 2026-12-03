package main

import (
	"bufio"
	"fmt"
	"os"
)

type MsgType int

const (
	ClientRead      MsgType = iota // R1
	ReadReply                      // R2
	ClientWrite                    // W1
	TransferRequest                // Cerere transfer (W2)
	TransferGrant                  // Confirmare transfer (W2)
	WriteDone                      // W3
	TriggerSync                    // Declansare SYNC din main
	UpdateBackup                   // W4
	AckBackup                      // W5
	SyncDone                       // Finalizare SYNC
)

type Message struct {
	Type    MsgType
	From    int
	Value   int
	ReplyCh chan Message
}

func runLocalWriteNode(id int, n int, inCh chan Message, allChans []chan Message) {
	localX := 0
	currentPrimary := 0

	for msg := range inCh {
		switch msg.Type {
		case ClientRead:
			msg.ReplyCh <- Message{Type: ReadReply, From: id, Value: localX}

		case ClientWrite:
			if currentPrimary != id {
				transferCh := make(chan Message)
				allChans[currentPrimary] <- Message{
					Type:    TransferRequest,
					From:    id,
					ReplyCh: transferCh,
				}
				grant := <-transferCh
				localX = grant.Value
				currentPrimary = id
			}

			localX = msg.Value
			msg.ReplyCh <- Message{Type: WriteDone, From: id}

		case TransferRequest:
			currentPrimary = msg.From
			msg.ReplyCh <- Message{
				Type:  TransferGrant,
				From:  id,
				Value: localX,
			}

		case TriggerSync:
			ackCh := make(chan Message, n-1)
			for i := 0; i < n; i++ {
				if i != id {
					allChans[i] <- Message{
						Type:    UpdateBackup,
						From:    id,
						Value:   localX,
						ReplyCh: ackCh,
					}
				}
			}

			for i := 0; i < n-1; i++ {
				<-ackCh
			}
			msg.ReplyCh <- Message{Type: SyncDone, From: id}

		case UpdateBackup:
			localX = msg.Value
			currentPrimary = msg.From
			msg.ReplyCh <- Message{Type: AckBackup, From: id}
		}
	}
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
		go runLocalWriteNode(i, n, allChans[i], allChans)
	}

	currentPrimary := 0
	clientReply := make(chan Message)

	for step := 0; step < m; step++ {
		op := nextStr()
		switch op {
		case "R":
			id := nextInt()
			allChans[id] <- Message{Type: ClientRead, ReplyCh: clientReply}
			res := <-clientReply
			fmt.Println(res.Value)

		case "W":
			id := nextInt()
			val := nextInt()
			allChans[id] <- Message{Type: ClientWrite, Value: val, ReplyCh: clientReply}
			<-clientReply
			currentPrimary = id

		case "SYNC":
			allChans[currentPrimary] <- Message{Type: TriggerSync, ReplyCh: clientReply}
			<-clientReply
		}
	}

	for i := 0; i < n; i++ {
		close(allChans[i])
	}
}
