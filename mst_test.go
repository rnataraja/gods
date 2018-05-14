package gods

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

var verts []string = []string{"edison", "tesla", "newton", "einstein" /* "curie", "raman", "tagore", "jobs", "musk", "mark", "gates"*/}

func Maxint() int {
	x := ^uint(0)
	x = (x >> 1)
	return int(x)
}

type testVertex struct {
	name string
}

type testGraph struct {
	graph *Graph
	verts map[string]*testVertex
}

var tGraphs map[string]testGraph

func (v *testVertex) GetVertexName() string {
	return v.name
}

func loadGraphs() error {
	file, err := os.Open("test_data/graph.dat")
	if err != nil {
		fmt.Printf("Failed to Read Graph Data file")
		return err
	}

	scanner := bufio.NewScanner(file)
	if scanner == nil {
		fmt.Printf("Failed to create scanner")
		return errors.New("Failed to Open Scanner")
	}

	tGraphs = make(map[string]testGraph)
	var name string
	state := "newgraph"
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			state = "newgraph"
			name = ""
			continue
		}
		switch state {
		case "newgraph":
			if !strings.Contains(line, "Graph") {
				fmt.Printf("Bad Line %s during newgraph state\n", line)
				return nil
			}
			name = strings.Split(line, ":")[1]
			tGraphs[name] = testGraph{graph: NewGraph(false, 32767)}
			fmt.Printf("New Graph Name is %s\n", name)
			state = "vertices"
		case "vertices":
			verts = strings.Split(line, ",")
			tg := tGraphs[name]
			graph := tg.graph
			tverts := make(map[string]*testVertex, len(verts))
			for _, v := range verts {
				vert := new(testVertex)
				vert.name = v
				tverts[v] = vert
				graph.AddVertex(&testVertex{name: v})
			}
			tg.verts = tverts
			tGraphs[name] = tg
			state = "edges"
		case "edges":
			eline := strings.Split(line, ":")
			v := eline[0]
			elist := strings.Split(eline[1], ",")
			tg := tGraphs[name]
			vf, ok := tg.verts[v]
			if !ok {
				fmt.Printf("From Vertex %s not found in vertices\n", v)
				return nil
			}
			for _, v := range elist {
				einfo := strings.Split(v, " ")
				vt, ok := tg.verts[einfo[0]]
				if !ok {
					fmt.Printf("To Vertex %s not found in vertices\n", v)
					return nil
				}
				cost, _ := strconv.ParseInt(einfo[1], 10, 32)
				tg.graph.AddEdge(vf, vt, int(cost), nil)
			}
		}
	}
	return nil
}

func TestMstLoadedGraphs(t *testing.T) {
	fmt.Println("Performing MST test for Loaded Graphs")

	for k, tg := range tGraphs {
		fmt.Printf("MST for Graph %s", k)
		tree := tg.graph.MinimumSpanningTree(tg.verts["A"])
		if tree == nil {
			fmt.Printf("Failed to obtain spanning tree\n")
		} else {
			fmt.Println(tree)
			for _, v := range tree {
				fmt.Printf("Node is %s ", v.GetVertex().GetVertexName())
				if v.GetParent() != nil {
					fmt.Printf("Parent is %s\n", v.GetParent().GetVertexName())
				} else {
					fmt.Printf("\n")
				}
			}
		}
	}
}

func test1Random() {

	var testVerts []*testVertex
	g := NewGraph(false, Maxint())
	fmt.Printf("Created New Graph %v\n", g)

	testVerts = make([]*testVertex, 0)
	for _, v := range verts {
		vert := new(testVertex)
		vert.name = v
		g.AddVertex(vert)
		testVerts = append(testVerts, vert)
	}

	fmt.Printf("Added all vertices\n")

	fmt.Printf("Try to obain MST\n")
	tree := g.MinimumSpanningTree(testVerts[0])
	if tree == nil {
		fmt.Printf("Failed to obtain spanning tree\n")
	} else {
		fmt.Printf("Spanning tree is %v\n", tree)
	}

	rand := rand.New(rand.NewSource(294633))
	for i := 0; i < 15; i++ {
		s := rand.Int31() % int32(len(verts))
		d := rand.Int31() % int32(len(verts))
		if s == d {
			i--
			continue
		}
		vf := testVerts[s]
		vt := testVerts[d]
		cost := int(rand.Int31()) % 32767
		err := g.AddEdge(vf, vt, cost, nil)
		if err != nil {
			fmt.Printf("Error %v Adding Edge between %s and %s\n", err, vf.GetVertexName(), vt.GetVertexName())
		} else {
			fmt.Printf("Added edge between %s and %s Cost %d\n", vf.GetVertexName(), vt.GetVertexName(), cost)
		}
	}

	tree = g.MinimumSpanningTree(testVerts[0])
	if tree == nil {
		fmt.Printf("Failed to obtain spanning tree\n")
	} else {
		fmt.Printf("Spanning tree is %v\n", tree)
	}
}

func TestAbcdefGraph(t *testing.T) {
	var testVerts []*testVertex
	g := NewGraph(false, 2048)
	fmt.Printf("Created New Graph %v\n", g)

	testVerts = make([]*testVertex, 6)
	testVerts[0] = new(testVertex)
	testVerts[1] = new(testVertex)
	testVerts[2] = new(testVertex)
	testVerts[3] = new(testVertex)
	testVerts[4] = new(testVertex)
	testVerts[5] = new(testVertex)

	testVerts[0].name = "A"
	testVerts[1].name = "B"
	testVerts[2].name = "C"
	testVerts[3].name = "D"

	for _, v := range testVerts {
		g.AddVertex(v)
		fmt.Printf("Graph is %s", g.SerializeGraph())
	}
	fmt.Printf("Graph is %s", g.SerializeGraph())

	g.AddEdge(testVerts[0], testVerts[1], 7, nil)
	g.AddEdge(testVerts[0], testVerts[2], 2, nil)
	g.AddEdge(testVerts[1], testVerts[2], 1, nil)
	g.AddEdge(testVerts[1], testVerts[3], 8, nil)
	g.AddEdge(testVerts[2], testVerts[3], 3, nil)

	fmt.Printf("Graph is %s", g.SerializeGraph())

	tree := g.MinimumSpanningTree(testVerts[0])
	if tree == nil {
		fmt.Printf("Failed to obtain spanning tree\n")
	} else {
		fmt.Println(tree)
		for _, v := range tree {
			fmt.Printf("Node is %s ", v.GetVertex().GetVertexName())
			if v.GetParent() != nil {
				fmt.Printf("Parent is %s\n", v.GetParent().GetVertexName())
			} else {
				fmt.Printf("\n")
			}
		}
	}
}

func TestAbcdGraph(t *testing.T) {

	var testVerts []*testVertex
	g := NewGraph(false, 2048)
	fmt.Printf("Created New Graph %v\n", g)

	testVerts = make([]*testVertex, 4)
	testVerts[0] = new(testVertex)
	testVerts[1] = new(testVertex)
	testVerts[2] = new(testVertex)
	testVerts[3] = new(testVertex)

	testVerts[0].name = "A"
	testVerts[1].name = "B"
	testVerts[2].name = "C"
	testVerts[3].name = "D"
	for _, v := range testVerts {
		g.AddVertex(v)
		fmt.Printf("Graph is %s", g.SerializeGraph())

	}
	fmt.Printf("Graph is %s", g.SerializeGraph())

	g.AddEdge(testVerts[0], testVerts[1], 7, nil)
	g.AddEdge(testVerts[0], testVerts[2], 2, nil)
	g.AddEdge(testVerts[1], testVerts[2], 1, nil)
	g.AddEdge(testVerts[1], testVerts[3], 8, nil)
	g.AddEdge(testVerts[2], testVerts[3], 3, nil)

	fmt.Printf("Graph is %s", g.SerializeGraph())

	tree := g.MinimumSpanningTree(testVerts[0])
	if tree == nil {
		fmt.Printf("Failed to obtain spanning tree\n")
	} else {
		fmt.Println(tree)
		for _, v := range tree {
			fmt.Printf("Node is %s ", v.GetVertex().GetVertexName())
			if v.GetParent() != nil {
				fmt.Printf("Parent is %s\n", v.GetParent().GetVertexName())
			} else {
				fmt.Printf("\n")
			}
		}
	}
}

func TestMain(m *testing.M) {
	err := loadGraphs()
	if err != nil {
		fmt.Printf("Failed to Load Graphs")
	}
	os.Exit(m.Run())
}
