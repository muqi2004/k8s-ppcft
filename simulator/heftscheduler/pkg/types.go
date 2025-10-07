package pkg

import (
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TaskInfo 表示HEFT算法中的任务信息
type TaskInfo struct {
	Pod              *v1.Pod           `json:"pod"`
	TaskID           string            `json:"taskId"`
	ComputationCost  float64           `json:"computationCost"`  // 计算成本
	Priority         float64           `json:"priority"`         // 任务优先级
	Deadline         time.Duration     `json:"deadline"`         // 截止时间
	Dependencies     []string          `json:"dependencies"`     // 依赖的任务ID
	EstimatedRuntime time.Duration     `json:"estimatedRuntime"` // 预估执行时间
	CPURequest       int64             `json:"cpuRequest"`       // CPU请求(毫核)
	MemoryRequest    int64             `json:"memoryRequest"`    // 内存请求(字节)
}


// HEFTScheduleResult HEFT调度结果
type HEFTScheduleResult struct {
	TaskSchedules []TaskSchedule    `json:"taskSchedules"`
	Makespan      time.Duration     `json:"makespan"`      // 总完成时间
	Efficiency    float64           `json:"efficiency"`    // 调度效率
	CreatedAt     metav1.Time       `json:"createdAt"`
}

// TaskSchedule 任务调度决策
type TaskSchedule struct {
	TaskID          string        `json:"taskId"`
	PodName         string        `json:"podName"`
	PodNamespace    string        `json:"podNamespace"`
	NodeID          string        `json:"nodeId"`
	NodeName        string        `json:"nodeName"`
	Priority        float64       `json:"priority"`
	EarliestStart   time.Time     `json:"earliestStart"`
	EarliestFinish  time.Time     `json:"earliestFinish"`
	ScheduledStart  time.Time     `json:"scheduledStart"`
	ScheduledFinish time.Time     `json:"scheduledFinish"`
	ExecutionTime   time.Duration `json:"executionTime"`
}

// HEFTSchedulerConfig HEFT调度器配置
type HEFTSchedulerConfig struct {
	// 是否启用两阶段调度
	EnableTwoStageScheduling bool `json:"enableTwoStageScheduling"`
	
	// 调度间隔
	SchedulingInterval time.Duration `json:"schedulingInterval"`
	
	// 最大批处理大小
	MaxBatchSize int `json:"maxBatchSize"`
	
	// 是否考虑任务依赖关系
	ConsiderDependencies bool `json:"considerDependencies"`
	
	// 网络拓扑权重
	NetworkTopologyWeight float64 `json:"networkTopologyWeight"`
	
	// 负载均衡权重
	LoadBalanceWeight float64 `json:"loadBalanceWeight"`
}

// SchedulingDecision 调度决策，用于传递给底层Kubernetes调度器
type SchedulingDecision struct {
	PodName      string            `json:"podName"`
	PodNamespace string            `json:"podNamespace"`
	NodeName     string            `json:"nodeName"`
	Annotations  map[string]string `json:"annotations"`  // 传递给调度器的额外信息
	Priority     int32             `json:"priority"`     // Kubernetes优先级
}

// BatchSchedulingRequest 批量调度请求
type BatchSchedulingRequest struct {
	Tasks []TaskInfo `json:"tasks"`
	Nodes []NodeInfo `json:"nodes"`
}

// BatchSchedulingResponse 批量调度响应
type BatchSchedulingResponse struct {
	Success   bool                  `json:"success"`
	Result    *HEFTScheduleResult   `json:"result,omitempty"`
	Decisions []SchedulingDecision  `json:"decisions"`
	Error     string                `json:"error,omitempty"`
	Timestamp metav1.Time           `json:"timestamp"`
}
