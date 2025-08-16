package network

// type NetAddr string
type NetAddr string

// RPC defines the structure of a message sent between nodes
type RPC struct {
	From    NetAddr // Source address
	Payload []byte  // Message payload
}

// Transport interface defines the methods required for communication between nodes
type Transport interface {
	Consume() <-chan RPC               // Channel to receive messages
	Connect(Transport) error           // Connect to another transport
	SendMessage(NetAddr, []byte) error // Send a message to a destination
	Addr() NetAddr
}
