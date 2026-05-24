package trie

import (
	"crypto/sha256"
	"encoding/hex"
)

const (
	// Node types
	NodeTypeNull   = 0
	NodeTypeBranch = 1
	NodeTypeExt    = 2
	NodeTypeLeaf   = 3
)

// Node represents a node in the Merkle Patricia Trie
type Node interface {
	Type() byte
	Hash() []byte
	Serialize() []byte
}

// NullNode represents an empty node
type NullNode struct{}

func (n *NullNode) Type() byte { return NodeTypeNull }
func (n *NullNode) Hash() []byte {
	h := sha256.Sum256([]byte{})
	return h[:]
}
func (n *NullNode) Serialize() []byte { return []byte{} }

// BranchNode has 16 children and an optional value
type BranchNode struct {
	Children [16]Node
	Value    []byte
	cached   []byte
}

func (n *BranchNode) Type() byte { return NodeTypeBranch }

func (n *BranchNode) Hash() []byte {
	serialized := n.Serialize()
	hash := sha256.Sum256(serialized)
	return hash[:]
}

func (n *BranchNode) Serialize() []byte {
	if n.cached != nil {
		return n.cached
	}

	var buf []byte
	buf = append(buf, NodeTypeBranch)

	for _, child := range n.Children {
		if child == nil || child.Type() == NodeTypeNull {
			buf = append(buf, 0)
		} else {
			childHash := child.Hash()
			if len(childHash) == 32 {
				buf = append(buf, 1)
				buf = append(buf, childHash...)
			} else {
				buf = append(buf, 0)
				buf = append(buf, child.Serialize()...)
			}
		}
	}

	if n.Value != nil {
		buf = append(buf, 1)
		buf = append(buf, n.Value...)
	} else {
		buf = append(buf, 0)
	}

	n.cached = buf
	return buf
}

// ExtensionNode has a shared prefix and a child node
type ExtensionNode struct {
	Key    []byte // nibbles
	Child  Node
	cached []byte
}

func (n *ExtensionNode) Type() byte { return NodeTypeExt }

func (n *ExtensionNode) Hash() []byte {
	serialized := n.Serialize()
	hash := sha256.Sum256(serialized)
	return hash[:]
}

func (n *ExtensionNode) Serialize() []byte {
	if n.cached != nil {
		return n.cached
	}

	var buf []byte
	buf = append(buf, NodeTypeExt)
	buf = append(buf, CompactEncode(n.Key)...)

	if n.Child == nil || n.Child.Type() == NodeTypeNull {
		buf = append(buf, 0)
	} else {
		childHash := n.Child.Hash()
		if len(childHash) == 32 {
			buf = append(buf, 1)
			buf = append(buf, childHash...)
		} else {
			buf = append(buf, 0)
			buf = append(buf, n.Child.Serialize()...)
		}
	}

	n.cached = buf
	return buf
}

// LeafNode has a key suffix and a value
type LeafNode struct {
	Key    []byte // nibbles
	Value  []byte
	cached []byte
}

func (n *LeafNode) Type() byte { return NodeTypeLeaf }

func (n *LeafNode) Hash() []byte {
	serialized := n.Serialize()
	hash := sha256.Sum256(serialized)
	return hash[:]
}

func (n *LeafNode) Serialize() []byte {
	if n.cached != nil {
		return n.cached
	}

	var buf []byte
	buf = append(buf, NodeTypeLeaf)
	buf = append(buf, CompactEncode(n.Key)...)
	buf = append(buf, n.Value...)

	n.cached = buf
	return buf
}

// DeserializeNode deserializes a node from bytes
func DeserializeNode(data []byte) Node {
	if len(data) == 0 {
		return &NullNode{}
	}

	nodeType := data[0]
	offset := 1

	switch nodeType {
	case NodeTypeBranch:
		node := &BranchNode{}
		for i := 0; i < 16; i++ {
			if data[offset] == 0 {
				node.Children[i] = &NullNode{}
				offset++
			} else if data[offset] == 1 {
				offset++
				if offset+32 > len(data) {
					node.Children[i] = &NullNode{}
				} else {
					// In a real implementation, we would look up the hash in the DB
					// For now, we'll create a placeholder
					node.Children[i] = &NullNode{}
					offset += 32
				}
			} else {
				// Inline node
				offset++
				child, newOffset := deserializeInlineNode(data, offset)
				node.Children[i] = child
				offset = newOffset
			}
		}

		if data[offset] == 1 {
			offset++
			node.Value = data[offset:]
		}

		return node

	case NodeTypeExt:
		// Find key length
		keyLen := int(data[offset])
		offset++
		key := data[offset : offset+keyLen]
		offset += keyLen

		var child Node
		if data[offset] == 0 {
			child = &NullNode{}
			offset++
		} else {
			offset++
			child, offset = deserializeInlineNode(data, offset)
		}

		return &ExtensionNode{
			Key:   CompactDecode(key),
			Child: child,
		}

	case NodeTypeLeaf:
		// Find key length
		keyLen := int(data[offset])
		offset++
		key := data[offset : offset+keyLen]
		offset += keyLen

		value := data[offset:]

		return &LeafNode{
			Key:   CompactDecode(key),
			Value: value,
		}

	default:
		return &NullNode{}
	}
}

func deserializeInlineNode(data []byte, offset int) (Node, int) {
	if offset >= len(data) {
		return &NullNode{}, offset
	}

	nodeType := data[offset]
	offset++

	switch nodeType {
	case NodeTypeBranch:
		node := &BranchNode{}
		for i := 0; i < 16; i++ {
			if data[offset] == 0 {
				node.Children[i] = &NullNode{}
				offset++
			} else {
				offset++
				child, newOffset := deserializeInlineNode(data, offset)
				node.Children[i] = child
				offset = newOffset
			}
		}

		if data[offset] == 1 {
			offset++
			node.Value = data[offset:]
		} else {
			offset++
		}

		return node, offset

	case NodeTypeExt:
		keyLen := int(data[offset])
		offset++
		key := data[offset : offset+keyLen]
		offset += keyLen

		child, newOffset := deserializeInlineNode(data, offset)
		return &ExtensionNode{
			Key:   CompactDecode(key),
			Child: child,
		}, newOffset

	case NodeTypeLeaf:
		keyLen := int(data[offset])
		offset++
		key := data[offset : offset+keyLen]
		offset += keyLen

		value := data[offset:]

		return &LeafNode{
			Key:   CompactDecode(key),
			Value: value,
		}, offset

	default:
		return &NullNode{}, offset
	}
}

// NodeToString returns a string representation of a node for debugging
func NodeToString(node Node, indent int) string {
	if node == nil || node.Type() == NodeTypeNull {
		return ""
	}

	var result string
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}

	switch node.Type() {
	case NodeTypeBranch:
		branch := node.(*BranchNode)
		result += prefix + "BranchNode:\n"
		for i, child := range branch.Children {
			if child != nil && child.Type() != NodeTypeNull {
				result += prefix + "  [" + hex.EncodeToString([]byte{byte(i)}) + "]:\n"
				result += NodeToString(child, indent+2)
			}
		}
		if branch.Value != nil {
			result += prefix + "  Value: " + hex.EncodeToString(branch.Value) + "\n"
		}

	case NodeTypeExt:
		ext := node.(*ExtensionNode)
		result += prefix + "ExtensionNode:\n"
		result += prefix + "  Key: " + hex.EncodeToString(ext.Key) + "\n"
		result += prefix + "  Child:\n"
		result += NodeToString(ext.Child, indent+2)

	case NodeTypeLeaf:
		leaf := node.(*LeafNode)
		result += prefix + "LeafNode:\n"
		result += prefix + "  Key: " + hex.EncodeToString(leaf.Key) + "\n"
		result += prefix + "  Value: " + hex.EncodeToString(leaf.Value) + "\n"
	}

	return result
}
