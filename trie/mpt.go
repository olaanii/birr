package trie

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"ethiopia-chain/storage"
)

var (
	ErrNotFound = errors.New("key not found in trie")
)

// MPTrie represents a Merkle Patricia Trie
type MPTrie struct {
	Root Node
	DB   *storage.DB
}

// NewMPTrie creates a new empty Merkle Patricia Trie
func NewMPTrie(db *storage.DB) *MPTrie {
	return &MPTrie{
		Root: &NullNode{},
		DB:   db,
	}
}

// Get retrieves a value from the trie by key
func (t *MPTrie) Get(key []byte) ([]byte, error) {
	nibbles := BytesToNibbles(key)
	nibbles = append(nibbles, 16) // Add terminator

	value, _, err := t.get(t.Root, nibbles)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (t *MPTrie) get(node Node, nibbles []byte) ([]byte, []byte, error) {
	if node == nil || node.Type() == NodeTypeNull {
		return nil, nil, ErrNotFound
	}

	switch node.Type() {
	case NodeTypeLeaf:
		leaf := node.(*LeafNode)
		if bytes.Equal(leaf.Key, nibbles) {
			return leaf.Value, leaf.Key, nil
		}
		return nil, nil, ErrNotFound

	case NodeTypeExt:
		ext := node.(*ExtensionNode)
		prefixLen := CommonPrefixLength(ext.Key, nibbles)

		if prefixLen == len(ext.Key) {
			return t.get(ext.Child, nibbles[prefixLen:])
		}

		return nil, nil, ErrNotFound

	case NodeTypeBranch:
		branch := node.(*BranchNode)
		if len(nibbles) == 0 {
			return branch.Value, nil, nil
		}

		idx := nibbles[0]
		return t.get(branch.Children[idx], nibbles[1:])

	default:
		return nil, nil, ErrNotFound
	}
}

// Put stores a key-value pair in the trie
func (t *MPTrie) Put(key, value []byte) error {
	nibbles := BytesToNibbles(key)
	nibbles = append(nibbles, 16) // Add terminator

	newRoot, err := t.put(t.Root, nibbles, value)
	if err != nil {
		return err
	}

	t.Root = newRoot
	return nil
}

func (t *MPTrie) put(node Node, nibbles []byte, value []byte) (Node, error) {
	if node == nil || node.Type() == NodeTypeNull {
		// Create new leaf node
		return &LeafNode{
			Key:   nibbles,
			Value: value,
		}, nil
	}

	switch node.Type() {
	case NodeTypeLeaf:
		leaf := node.(*LeafNode)
		prefixLen := CommonPrefixLength(leaf.Key, nibbles)

		if prefixLen == len(leaf.Key) {
			// Replace existing leaf
			return &LeafNode{
				Key:   nibbles,
				Value: value,
			}, nil
		}

		// Split into extension/branch
		return t.splitLeaf(leaf, nibbles, value, prefixLen)

	case NodeTypeExt:
		ext := node.(*ExtensionNode)
		prefixLen := CommonPrefixLength(ext.Key, nibbles)

		if prefixLen == 0 {
			// No common prefix, need to create branch
			return t.createBranch(ext, nibbles, value)
		}

		if prefixLen < len(ext.Key) {
			// Partial match, split extension
			return t.splitExtension(ext, nibbles, value, prefixLen)
		}

		// Full match, recurse into child
		newChild, err := t.put(ext.Child, nibbles[prefixLen:], value)
		if err != nil {
			return nil, err
		}

		return &ExtensionNode{
			Key:   ext.Key,
			Child: newChild,
		}, nil

	case NodeTypeBranch:
		branch := node.(*BranchNode)

		if len(nibbles) == 0 {
			// Update branch value
			newBranch := &BranchNode{
				Children: branch.Children,
				Value:    value,
			}
			return newBranch, nil
		}

		idx := nibbles[0]
		newChild, err := t.put(branch.Children[idx], nibbles[1:], value)
		if err != nil {
			return nil, err
		}

		newBranch := &BranchNode{
			Children: branch.Children,
			Value:    branch.Value,
		}
		newBranch.Children[idx] = newChild

		return t.compressBranch(newBranch), nil

	default:
		return nil, errors.New("unknown node type")
	}
}

func (t *MPTrie) splitLeaf(leaf *LeafNode, nibbles []byte, value []byte, prefixLen int) (Node, error) {
	// Create new branch
	branch := &BranchNode{}

	// Set the diverging paths
	if prefixLen < len(leaf.Key) {
		// Original leaf becomes extension
		branch.Children[leaf.Key[prefixLen]] = &LeafNode{
			Key:   leaf.Key[prefixLen+1:],
			Value: leaf.Value,
		}
	}

	if prefixLen < len(nibbles) {
		// New value becomes leaf
		branch.Children[nibbles[prefixLen]] = &LeafNode{
			Key:   nibbles[prefixLen+1:],
			Value: value,
		}
	}

	// If there's a common prefix, create extension
	if prefixLen > 0 {
		return &ExtensionNode{
			Key:   leaf.Key[:prefixLen],
			Child: t.compressBranch(branch),
		}, nil
	}

	return t.compressBranch(branch), nil
}

func (t *MPTrie) splitExtension(ext *ExtensionNode, nibbles []byte, value []byte, prefixLen int) (Node, error) {
	// Create branch at split point
	branch := &BranchNode{}

	// Original extension continues
	branch.Children[ext.Key[prefixLen]] = &ExtensionNode{
		Key:   ext.Key[prefixLen+1:],
		Child: ext.Child,
	}

	// New value
	branch.Children[nibbles[prefixLen]] = &LeafNode{
		Key:   nibbles[prefixLen+1:],
		Value: value,
	}

	// If there's remaining prefix, create extension
	if prefixLen > 0 {
		return &ExtensionNode{
			Key:   ext.Key[:prefixLen],
			Child: t.compressBranch(branch),
		}, nil
	}

	return t.compressBranch(branch), nil
}

func (t *MPTrie) createBranch(ext *ExtensionNode, nibbles []byte, value []byte) (Node, error) {
	branch := &BranchNode{}

	// Extension goes to its first nibble
	branch.Children[ext.Key[0]] = &ExtensionNode{
		Key:   ext.Key[1:],
		Child: ext.Child,
	}

	// New value goes to its first nibble
	branch.Children[nibbles[0]] = &LeafNode{
		Key:   nibbles[1:],
		Value: value,
	}

	return t.compressBranch(branch), nil
}

func (t *MPTrie) compressBranch(branch *BranchNode) Node {
	// Count non-null children
	var nonNullCount int
	var lastIdx int
	var lastChild Node

	for i, child := range branch.Children {
		if child != nil && child.Type() != NodeTypeNull {
			nonNullCount++
			lastIdx = i
			lastChild = child
		}
	}

	// If only one child and no value, compress to extension
	if nonNullCount == 1 && branch.Value == nil {
		return &ExtensionNode{
			Key:   []byte{byte(lastIdx)},
			Child: lastChild,
		}
	}

	// If only one child and has value, can't compress
	return branch
}

// Delete removes a key from the trie
func (t *MPTrie) Delete(key []byte) error {
	nibbles := BytesToNibbles(key)
	nibbles = append(nibbles, 16) // Add terminator

	newRoot, deleted, err := t.delete(t.Root, nibbles)
	if err != nil {
		return err
	}

	if !deleted {
		return ErrNotFound
	}

	t.Root = newRoot
	return nil
}

func (t *MPTrie) delete(node Node, nibbles []byte) (Node, bool, error) {
	if node == nil || node.Type() == NodeTypeNull {
		return nil, false, ErrNotFound
	}

	switch node.Type() {
	case NodeTypeLeaf:
		leaf := node.(*LeafNode)
		if bytes.Equal(leaf.Key, nibbles) {
			return &NullNode{}, true, nil
		}
		return leaf, false, ErrNotFound

	case NodeTypeExt:
		ext := node.(*ExtensionNode)
		prefixLen := CommonPrefixLength(ext.Key, nibbles)

		if prefixLen < len(ext.Key) {
			return ext, false, ErrNotFound
		}

		newChild, deleted, err := t.delete(ext.Child, nibbles[prefixLen:])
		if err != nil {
			return nil, false, err
		}

		if !deleted {
			return ext, false, nil
		}

		// If child was deleted and is now null, delete this extension too
		if newChild == nil || newChild.Type() == NodeTypeNull {
			return &NullNode{}, true, nil
		}

		// If child is now a leaf, merge
		if newChild.Type() == NodeTypeLeaf {
			leaf := newChild.(*LeafNode)
			return &LeafNode{
				Key:   append(ext.Key, leaf.Key...),
				Value: leaf.Value,
			}, true, nil
		}

		// If child is now an extension, merge
		if newChild.Type() == NodeTypeExt {
			childExt := newChild.(*ExtensionNode)
			return &ExtensionNode{
				Key:   append(ext.Key, childExt.Key...),
				Child: childExt.Child,
			}, true, nil
		}

		return &ExtensionNode{
			Key:   ext.Key,
			Child: newChild,
		}, true, nil

	case NodeTypeBranch:
		branch := node.(*BranchNode)

		if len(nibbles) == 0 {
			// Delete value from branch
			newBranch := &BranchNode{
				Children: branch.Children,
				Value:    nil,
			}
			return t.compressBranch(newBranch), true, nil
		}

		idx := nibbles[0]
		newChild, deleted, err := t.delete(branch.Children[idx], nibbles[1:])
		if err != nil {
			return nil, false, err
		}

		if !deleted {
			return branch, false, nil
		}

		newBranch := &BranchNode{
			Children: branch.Children,
			Value:    branch.Value,
		}
		newBranch.Children[idx] = newChild

		return t.compressBranch(newBranch), true, nil

	default:
		return nil, false, errors.New("unknown node type")
	}
}

// GetRoot returns the hash of the root node
func (t *MPTrie) GetRoot() []byte {
	if t.Root == nil {
		h := sha256.Sum256([]byte{})
		return h[:]
	}
	return t.Root.Hash()
}

// GetRootNode returns the root node
func (t *MPTrie) GetRootNode() Node {
	return t.Root
}

// SetRoot sets the root node
func (t *MPTrie) SetRoot(node Node) {
	t.Root = node
}

// Commit serializes the trie and stores nodes in the database
func (t *MPTrie) Commit() error {
	if t.DB == nil {
		return errors.New("database not set")
	}

	// Serialize all nodes and store in DB
	return t.commitNode(t.Root)
}

func (t *MPTrie) commitNode(node Node) error {
	if node == nil || node.Type() == NodeTypeNull {
		return nil
	}

	serialized := node.Serialize()
	hash := node.Hash()

	// Store in DB
	if err := t.DB.Put(hash, serialized); err != nil {
		return err
	}

	// Recursively commit children
	switch n := node.(type) {
	case *BranchNode:
		for _, child := range n.Children {
			if err := t.commitNode(child); err != nil {
				return err
			}
		}
	case *ExtensionNode:
		if err := t.commitNode(n.Child); err != nil {
			return err
		}
	}

	return nil
}

// VerifyProof verifies a Merkle proof for a given key
func (t *MPTrie) VerifyProof(rootHash, key, proof []byte) (bool, error) {
	// In a full implementation, this would verify the proof
	// For now, return false as placeholder
	return false, errors.New("proof verification not implemented")
}
