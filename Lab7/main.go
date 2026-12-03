package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}

func (node *Node) Bcast(nodes []*Node, round int, val int) {
	for _, peer := range nodes {
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    round,
			Value:    val,
		}
	}
}

func (node *Node) MaliciousBcastState(nodes []*Node) {
	for _, peer := range nodes {
		randVal := rand.Intn(2)
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    1,
			Value:    randVal,
		}
	}
}

func (node *Node) MaliciousBcastTie(nodes []*Node) {
	for _, peer := range nodes {
		randVal := rand.Intn(2)
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    2,
			Value:    randVal,
		}
	}
}

func calculateMajority(values []int, n int) (int, int) {
	count1 := 0
	for _, v := range values {
		if v == 1 {
			count1++
		}
	}
	count0 := n - count1

	if count1 >= (n/2)+1 {
		return 1, count1
	}
	return 0, count0
}

func (node *Node) run(nodes []*Node, wg *sync.WaitGroup, barrier1, barrier2 *sync.WaitGroup, results chan<- int) {
	defer wg.Done()

	t := 0
	for {
		if node.isByzantine {
			node.MaliciousBcastState(nodes)
		} else {
			node.Bcast(nodes, 1, node.x)
		}

		var round1Values []int
		var round2Buffer []Message

		for len(round1Values) < node.n {
			msg := <-node.inbox
			if msg.Round == 1 {
				round1Values = append(round1Values, msg.Value)
			} else {
				round2Buffer = append(round2Buffer, msg)
			}
		}

		barrier1.Done()
		barrier1.Wait()

		maj, mult := calculateMajority(round1Values, node.n)

		if node.id == t {
			if node.isByzantine {
				node.MaliciousBcastTie(nodes)
			} else {
				node.Bcast(nodes, 2, maj)
			}
		}

		var tie int
		receivedTie := false

		for _, msg := range round2Buffer {
			if msg.Round == 2 && msg.SenderID == t {
				tie = msg.Value
				receivedTie = true
				break
			}
		}

		for !receivedTie {
			msg := <-node.inbox
			if msg.Round == 2 && msg.SenderID == t {
				tie = msg.Value
				receivedTie = true
			}
		}

		if !node.isByzantine {
			if float64(mult) > float64(node.n)/2.0+float64(node.s) {
				node.x = maj
			} else {
				node.x = tie
			}
		} else {
			node.x = rand.Intn(2)
		}

		barrier2.Done()
		barrier2.Wait()

		if t > node.s+1 {
			if !node.isByzantine {
				results <- node.x
			}
			return
		}

		t++
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var n, s int
	if _, err := fmt.Scan(&n, &s); err != nil {
		return
	}

	if n <= 4*s {
		fmt.Println("Eroare: Conditia n > 4s nu este indeplinita.")
		return
	}

	initialStates := make([]int, n)
	var firstToken string
	fmt.Scan(&firstToken)

	if len(firstToken) == n {
		for i := 0; i < n; i++ {
			initialStates[i] = int(firstToken[i] - '0')
		}
	} else {
		initialStates[0] = int(firstToken[0] - '0')
		for i := 1; i < n; i++ {
			fmt.Scan(&initialStates[i])
		}
	}

	byzantineMap := make(map[int]bool)
	perm := rand.Perm(n)
	for i := 0; i < s; i++ {
		byzantineMap[perm[i]] = true
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:          i,
			x:           initialStates[i],
			s:           s,
			n:           n,
			isByzantine: byzantineMap[i],
			inbox:       make(chan Message, n*n*2),
		}
	}

	results := make(chan int, n-s)

	runSynchronousSimulation(nodes, results)

	close(results)
	finalConsensus := <-results
	fmt.Println(finalConsensus)
}

func runSynchronousSimulation(nodes []*Node, results chan<- int) {
	n := len(nodes)
	s := nodes[0].s
	t := 0

	for {
		var wg sync.WaitGroup

		wg.Add(n)
		for i := 0; i < n; i++ {
			go func(node *Node) {
				defer wg.Done()
				if node.isByzantine {
					node.MaliciousBcastState(nodes)
				} else {
					node.Bcast(nodes, 1, node.x)
				}
			}(nodes[i])
		}
		wg.Wait()

		majs := make([]int, n)
		mults := make([]int, n)
		for i := 0; i < n; i++ {
			vals := make([]int, n)
			for j := 0; j < n; j++ {
				msg := <-nodes[i].inbox
				vals[j] = msg.Value
			}
			majs[i], mults[i] = calculateMajority(vals, n)
		}

		leader := nodes[t]
		if leader.isByzantine {
			leader.MaliciousBcastTie(nodes)
		} else {
			leader.Bcast(nodes, 2, majs[t])
		}

		for i := 0; i < n; i++ {
			msg := <-nodes[i].inbox
			tie := msg.Value

			if !nodes[i].isByzantine {
				if float64(mults[i]) > float64(n)/2.0+float64(s) {
					nodes[i].x = majs[i]
				} else {
					nodes[i].x = tie
				}
			} else {
				nodes[i].x = rand.Intn(2)
			}
		}

		if t > s+1 {
			for i := 0; i < n; i++ {
				if !nodes[i].isByzantine {
					results <- nodes[i].x
				}
			}
			return
		}

		t++
	}
}
