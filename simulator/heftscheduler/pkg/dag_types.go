package pkg

import (
	"time"
)

// DAGTask DAG任务定义
type DAGTask struct {
	TaskID            int             `json:"taskId"`
	Name              string          `json:"name"`
	ComputationCost   float64         `json:"computationCost"`   // 计算量
	MemoryRequirement int64           `json:"memoryRequirement"` // 内存需求(MB)
	CPURequirement    int64           `json:"cpuRequirement"`    // CPU需求(毫核)
	GPURequirement    int64           `json:"gpuRequirement"`    // GPU需求(个数)
	DockerImage       string          `json:"dockerImage"`       // Docker镜像
	Dependencies      []int           `json:"dependencies"`      // 依赖的任务ID列表
	CommunicationData map[int]float64 `json:"communicationData"` // 与其他任务的通信数据量
	Priority          float64         `json:"priority"`          // 计算得出的优先级
	RankUp            float64         `json:"rankUp"`            // 向上排序值
	RankDown          float64         `json:"rankDown"`          // 向下排序值
	// PEFT算法专用字段
	OptimisticCostTable []float64 `json:"optimisticCostTable"` // 优化成本表(PEFT)

	// PPCFT算法专用字段
	CPM                []float64 `json:"cpm"`                // Cost Prediction Matrix
	HCPM               []float64 `json:"hcpm"`               // Historical Cost Prediction Matrix
	CCM                []float64 `json:"ccm"`                // Conflict-Aware Cost Matrix
	PredictedProcessor int       `json:"predictedProcessor"` // 预测分配的处理器
	HarmonicRank       float64   `json:"harmonicRank"`       // 基于CPM调和平均数的排序值
}

// DAGMatrix DAG依赖矩阵
type DAGMatrix struct {
	TaskCount int         `json:"taskCount"`
	Matrix    [][]float64 `json:"matrix"` // 通信传输量矩阵 [i][j] = 任务i到任务j的数据传输量
}

// TaskPerformanceMatrix 任务性能矩阵
type TaskPerformanceMatrix struct {
	TaskCount int                   `json:"taskCount"`
	Tasks     []TaskPerformanceData `json:"tasks"`
}

// TaskPerformanceData 任务性能数据
type TaskPerformanceData struct {
	TaskID            int     `json:"taskId"`
	ComputationCost   float64 `json:"computationCost"`   // 计算量
	MemoryRequirement int64   `json:"memoryRequirement"` // 内存需求(MB)
	CPURequirement    int64   `json:"cpuRequirement"`    // CPU需求(毫核)
	GPURequirement    int64   `json:"gpuRequirement"`    // GPU需求(个数)
	DockerImage       string  `json:"dockerImage"`       // Docker镜像
}

// DAGScheduleResult DAG调度结果
type DAGScheduleResult struct {
	Tasks              []DAGTaskSchedule `json:"tasks"`
	Makespan           time.Duration     `json:"makespan"`           // 总完成时间
	CriticalPath       []int             `json:"criticalPath"`       // 关键路径
	AverageUtilization float64           `json:"averageUtilization"` // 平均资源利用率
	SchedulingTime     time.Duration     `json:"schedulingTime"`     // 调度计算时间
	CreatedAt          time.Time         `json:"createdAt"`
}

// DAGTaskSchedule DAG任务调度信息
type DAGTaskSchedule struct {
	TaskID            int           `json:"taskId"`
	TaskName          string        `json:"taskName"`
	NodeID            string        `json:"nodeId"`
	NodeName          string        `json:"nodeName"`
	StartTime         time.Time     `json:"startTime"`
	EndTime           time.Time     `json:"endTime"`
	Duration          time.Duration `json:"duration"`
	Priority          float64       `json:"priority"`
	Dependencies      []int         `json:"dependencies"`
	CPUUsage          int64         `json:"cpuUsage"`          // 实际CPU使用(毫核)
	MemoryUsage       int64         `json:"memoryUsage"`       // 实际内存使用(MB)
	GPUUsage          int64         `json:"gpuUsage"`          // 实际GPU使用
	CommunicationTime time.Duration `json:"communicationTime"` // 通信时间
	WaitTime          time.Duration `json:"waitTime"`          // 等待时间
}

// GanttChartData 甘特图数据
type GanttChartData struct {
	Timeline     []TimeSlot        `json:"timeline"`
	Nodes        []NodeInfo        `json:"nodes"`
	Summary      SchedulingSummary `json:"summary"`
	CriticalPath []int             `json:"criticalPath"`
}

// TimeSlot 时间片
type TimeSlot struct {
	StartTime time.Time      `json:"startTime"`
	EndTime   time.Time      `json:"endTime"`
	Duration  time.Duration  `json:"duration"`
	Tasks     []TimeSlotTask `json:"tasks"`
}

// TimeSlotTask 时间片中的任务
type TimeSlotTask struct {
	TaskID      int    `json:"taskId"`
	TaskName    string `json:"taskName"`
	NodeName    string `json:"nodeName"`
	CPUUsage    int64  `json:"cpuUsage"`
	MemoryUsage int64  `json:"memoryUsage"`
	GPUUsage    int64  `json:"gpuUsage"` // GPU使用量
	Status      string `json:"status"`   // running, waiting, communicating
}

// SchedulingSummary 调度摘要
type SchedulingSummary struct {
	TotalTasks         int           `json:"totalTasks"`
	TotalNodes         int           `json:"totalNodes"`
	Makespan           time.Duration `json:"makespan"`
	AverageUtilization float64       `json:"averageUtilization"`
	CriticalPathLength int           `json:"criticalPathLength"`
	ParallelismDegree  float64       `json:"parallelismDegree"`
}

// DAGUploadRequest DAG上传请求
type DAGUploadRequest struct {
	DependencyMatrix    string `json:"dependencyMatrix"`    // 依赖矩阵文件内容
	PerformanceMatrix   string `json:"performanceMatrix"`   // 性能矩阵文件内容
	SchedulingAlgorithm string `json:"schedulingAlgorithm"` // 调度算法 (heft, cpop, etc.)
}

// DAGUploadResponse DAG上传响应
type DAGUploadResponse struct {
	Success        bool               `json:"success"`
	TaskGraph      []DAGTask          `json:"taskGraph,omitempty"`
	ScheduleResult *DAGScheduleResult `json:"scheduleResult,omitempty"`
	GanttChart     *GanttChartData    `json:"ganttChart,omitempty"`
	Error          string             `json:"error,omitempty"`
	Timestamp      time.Time          `json:"timestamp"`
}

// MatrixFileFormat 矩阵文件格式定义
type MatrixFileFormat struct {
	// 依赖矩阵格式:
	// 第一行: 任务数量 n
	// 接下来n行n列: 通信传输量矩阵
	// matrix[i][j] = 任务i到任务j的数据传输量(MB)
	// 如果没有依赖关系则为0

	// 性能矩阵格式:
	// 第一行: 任务数量 n
	// 接下来n行，每行格式: taskId computationCost memoryRequirement cpuRequirement dockerImage
	// 例如: 0 100.5 1024 500 ubuntu:20.04
}

// NodePerformanceProfile 节点性能配置
type NodePerformanceProfile struct {
	NodeID           string      `json:"nodeId"`
	ComputePower     float64     `json:"computePower"`            // 计算能力系数
	NetworkLatency   float64     `json:"networkLatency"`          // 网络延迟(ms)
	NetworkBandwidth float64     `json:"networkBandwidth"`        // 网络带宽(MB/s)
	CPUCapacity      int64       `json:"cpuCapacity"`             // CPU容量(毫核)
	MemoryCapacity   int64       `json:"memoryCapacity"`          // 内存容量(MB)
	GPUCapacity      int64       `json:"gpuCapacity"`             // GPU容量(个数)
	NetworkMatrix    [][]float64 `json:"networkMatrix,omitempty"` // 网络通信矩阵
	NodeIndex        int         `json:"nodeIndex,omitempty"`     // 节点在矩阵中的索引
}

// NodeInfo 节点信息
type NodeInfo struct {
	Node            *NodePerformanceProfile `json:"node"`
	NodeID          string                  `json:"nodeId"`
	ComputePower    float64                 `json:"computePower"`
	NetworkLatency  float64                 `json:"networkLatency"`
	CPUCapacity     int64                   `json:"cpuCapacity"`
	MemoryCapacity  int64                   `json:"memoryCapacity"`
	CPUAllocated    int64                   `json:"cpuAllocated"`
	MemoryAllocated int64                   `json:"memoryAllocated"`
	ScheduledTasks  []ScheduledTask         `json:"scheduledTasks"`
}

// ScheduledTask 已调度任务
type ScheduledTask struct {
	TaskID    int           `json:"taskId"`
	StartTime time.Time     `json:"startTime"`
	EndTime   time.Time     `json:"endTime"`
	Duration  time.Duration `json:"duration"`
}

// ClusterConfig 集群配置
type ClusterConfig struct {
	Nodes         []ClusterNode   `json:"nodes"`
	NetworkMatrix NetworkMatrix   `json:"networkMatrix"`
	Metadata      ClusterMetadata `json:"metadata"`
}

// ClusterNode 集群节点配置
type ClusterNode struct {
	NodeID           string  `json:"nodeId"`
	ComputePower     float64 `json:"computePower"`
	NetworkLatency   float64 `json:"networkLatency"`
	NetworkBandwidth float64 `json:"networkBandwidth"` // 添加网络带宽字段
	CPUCapacity      int64   `json:"cpuCapacity"`
	MemoryCapacity   int64   `json:"memoryCapacity"`
	GPUCapacity      int64   `json:"gpuCapacity"`
	Description      string  `json:"description"`
}

// NetworkMatrix 网络通信矩阵
type NetworkMatrix struct {
	Description string      `json:"description"`
	Matrix      [][]float64 `json:"matrix"`
}

// ClusterMetadata 集群元数据
type ClusterMetadata struct {
	Version     string `json:"version"`
	Description string `json:"description"`
	Created     string `json:"created"`
}
