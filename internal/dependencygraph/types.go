package dependencygraph

type Node struct {
	Kind      string
	Name      string
	Namespace string
}

type EdgeType string

const (
	EdgeDependsOn  EdgeType = "depends_on"
	EdgeSelects    EdgeType = "selects"
	EdgeReferences EdgeType = "references"
)

type Edge struct {
	From   Node
	To     Node
	Type   EdgeType
	Reason string
}
