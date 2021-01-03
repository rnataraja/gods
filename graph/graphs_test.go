package graph

import (
	"bufio"
	"errors"
	"fmt"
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
	file, err := os.Open("../test_data/graph.dat")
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
		} else if strings.IndexAny(line, "#") == 0 {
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
			fmt.Printf("Vertices ")
			for _, v := range verts {
				fmt.Printf("%s ", v)
				vert := new(testVertex)
				vert.name = v
				tverts[v] = vert
				graph.AddVertex(&testVertex{name: v})
			}
			fmt.Printf("\n")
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
				fmt.Printf("Edge %s -> %s Cost %d \n", vf.GetVertexName(), vt.GetVertexName(), cost)
				tg.graph.AddEdge(vf, vt, int(cost), nil)
			}
		}
	}
	return nil
}

func TestMstLoadedGraphs(t *testing.T) {
	fmt.Println("Performing MST test for Loaded Graphs")
	for k, tg := range tGraphs {
		fmt.Printf("MST for Graph %s\n", k)
		tree := tg.graph.MinimumSpanningTree(tg.verts["A"], false)
		if tree == nil {
			fmt.Printf("Failed to obtain spanning tree\n")
		} else {
			for _, v := range tree {
				fmt.Printf("\tNode is %s ", v.GetVertex().GetVertexName())
				if v.GetParent() != nil {
					fmt.Printf("\tParent is %s\n", v.GetParent().GetVertexName())
				} else {
					fmt.Printf("\n")
				}
			}
		}
	}
	fmt.Println("Done Calculating MST for Loaded Graphs")
}

func TestMstAbcdGraph(t *testing.T) {

	var testVerts []*testVertex

	fmt.Printf("MST for ABCD Graph\n")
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
	}

	g.AddEdge(testVerts[0], testVerts[1], 7, nil)
	g.AddEdge(testVerts[0], testVerts[2], 2, nil)
	g.AddEdge(testVerts[1], testVerts[2], 1, nil)
	g.AddEdge(testVerts[1], testVerts[3], 8, nil)
	g.AddEdge(testVerts[2], testVerts[3], 3, nil)

	tree := g.MinimumSpanningTree(testVerts[0], false)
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

func TestDijkstraLoadedGraphs(t *testing.T) {
	fmt.Println("Performing MST test for Loaded Graphs")
	for k, tg := range tGraphs {
		fmt.Printf("Dijkstra for Graph %s\n", k)

		if k != "Disjoint" {
			continue
		}
		paths := tg.graph.Dijkstra(tg.verts["A"])
		if paths == nil {
			fmt.Printf("Failed to obtain Shortest Paths for Graph %s\n", k)
		}
		for k, v := range paths {
			fmt.Printf("Path for Vertex %s : ", k)
			for _, v2 := range v {
				fmt.Printf("%s <- ", v2.GetVertexName())
			}
			fmt.Printf("\n")
		}
		break
	}
	fmt.Println("Done Calculating Shortest Path for Loaded Graphs")
}

func TestMain(m *testing.M) {
	err := loadGraphs()
	if err != nil {
		fmt.Printf("Failed to Load Graphs")
	}
	os.Exit(m.Run())
}
