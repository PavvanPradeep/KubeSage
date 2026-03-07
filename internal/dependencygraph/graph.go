package dependencygraph

// Graph is a directed dependency graph of Kubernetes resources.
type Graph struct {
	nodes map[Node]struct{}
	outEdges map[Node][]Edge
	inEdges map[Node][]Edge
}

func NewGraph() *Graph {
	return &Graph{
		nodes:    make(map[Node]struct{}),
		outEdges: make(map[Node][]Edge),
		inEdges:  make(map[Node][]Edge),
	}
}

func (g *Graph) AddNode(node Node) {
	g.nodes[node] = struct{}{}
}

// AddEdge adds a directed edge. It does NOT implicitly register the endpoints
func (g *Graph) AddEdge(edge Edge) {
	g.outEdges[edge.From] = append(g.outEdges[edge.From], edge)
	g.inEdges[edge.To] = append(g.inEdges[edge.To], edge)
}

func (g *Graph) GetDependencies(node Node) []Edge {
	return g.outEdges[node]
}

func (g *Graph) GetDependents(node Node) []Edge {
	return g.inEdges[node]
}

// FindBrokenEdges returns edges whose target node was never explicitly added via AddNode.
func (g *Graph) FindBrokenEdges() []Edge {
	var broken []Edge
	for _, edges := range g.outEdges {
		for _, e := range edges {
			if _, exists := g.nodes[e.To]; !exists {
				broken = append(broken, e)
			}
		}
	}
	return broken
}

func (g *Graph) NodeExists(node Node) (Node, bool) {
	_, ok := g.nodes[node]
	return node, ok
}

func (g *Graph) Nodes() []Node {
	result := make([]Node, 0, len(g.nodes))
	for n := range g.nodes {
		result = append(result, n)
	}
	return result
}
