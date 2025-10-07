package main

import (
	"encoding/json"
	"fmt"
)

type ClusterNode struct {
	NodeID           string  `json:"nodeId"`
	ComputePower     float64 `json:"computePower"`
	NetworkLatency   float64 `json:"networkLatency"`
	NetworkBandwidth float64 `json:"networkBandwidth"`
	CPUCapacity      int64   `json:"cpuCapacity"`
	MemoryCapacity   int64   `json:"memoryCapacity"`
	GPUCapacity      int64   `json:"gpuCapacity"`
	Description      string  `json:"description"`
}

type NetworkMatrix struct {
	Description string      `json:"description"`
	Matrix      [][]float64 `json:"matrix"`
}

type ClusterConfig struct {
	Nodes         []ClusterNode `json:"nodes"`
	NetworkMatrix NetworkMatrix `json:"networkMatrix"`
}

func main() {
	jsonData := `{
  "nodes": [
    {
      "nodeId": "cpu-node",
      "computePower": 2.0,
      "cpuCapacity": 1000,
      "memoryCapacity": 2048,
      "gpuCapacity": 0,
      "networkLatency": 2.0,
      "networkBandwidth": 1000.0,
      "description": "CPU优化节点"
    }
  ],
  "networkMatrix": {
    "description": "节点间网络延迟矩阵 (毫秒)",
    "matrix": [
      [0, 12, 20, 6]
    ]
  }
}`

	var config ClusterConfig
	err := json.Unmarshal([]byte(jsonData), &config)
	if err != nil {
		fmt.Printf("解析错误: %v\n", err)
		return
	}

	fmt.Printf("节点数量: %d\n", len(config.Nodes))
	for i, node := range config.Nodes {
		fmt.Printf("节点%d: ID=%s, NetworkBandwidth=%.1f\n", i, node.NodeID, node.NetworkBandwidth)
	}
}
