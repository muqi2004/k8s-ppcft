package heft

import (
    "context"
    "math/rand"
    "strconv"
    "time"

    v1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/runtime"
    framework "k8s.io/kubernetes/pkg/scheduler/framework"
)

// 插件对象
type HEFT struct {
    handle framework.Handle
}

var _ framework.ScorePlugin = &HEFT{}

// Name 是插件名称
func (h *HEFT) Name() string { return "HEFT" }

// ScoreExtensions 可选接口，这里不需要
func (h *HEFT) ScoreExtensions() framework.ScoreExtensions { return nil }

// Score 核心打分逻辑
func (h *HEFT) Score(ctx context.Context, state *framework.CycleState,
    pod *v1.Pod, nodeName string) (int64, *framework.Status) {

    // ======= 检查是否有HEFT预调度决策 =======
    if targetNode, hasDecision := getHEFTSchedulingDecision(pod); hasDecision {
        if targetNode == nodeName {
            // 如果当前节点是HEFT预选的目标节点，给予最高分
            return 100, framework.NewStatus(framework.Success, "HEFT pre-scheduled target node")
        } else {
            // 如果当前节点不是目标节点，给予最低分
            return 0, framework.NewStatus(framework.Success, "Not HEFT pre-scheduled target node")
        }
    }

    // ======= 如果没有预调度决策，执行原有HEFT计算 =======
    // 1. 从Pod annotations获取任务计算量
    taskCost := getTaskCostFromPod(pod)
    
    // 2. 从Pod资源请求获取额外权重
    cpuWeight := getCPUWeightFromPod(pod)
    memoryWeight := getMemoryWeightFromPod(pod)
    
    // 3. 获取节点计算性能
    computeFactor := nodeComputePower(nodeName)
    
    // 4. 计算通信开销
    commCost := networkCost(nodeName)

    // ======= HEFT算法核心计算 =======
    // 综合任务成本 = 基础任务量 + CPU权重 + 内存权重
    totalTaskCost := taskCost + cpuWeight + memoryWeight
    
    // EFT (Earliest Finish Time) = 计算时间 + 通信时间
    eft := totalTaskCost/computeFactor + commCost

    // 转换为Kubernetes评分 (0-100，EFT越小分越高)
    score := int64(100 - int(eft))
    if score < 0 {
        score = 0
    }
    return score, framework.NewStatus(framework.Success, "")
}

// 模拟节点的计算能力
func nodeComputePower(node string) float64 {
    // 实际可从 node label/annotation 中获取
    seed := int64(0)
    for _, c := range node {
        seed += int64(c)
    }
    r := rand.New(rand.NewSource(seed))
    return 0.5 + r.Float64()*1.5
}

// 模拟节点的通信开销
func networkCost(node string) float64 {
    // 实际可根据网络拓扑、带宽测量
    seed := time.Now().UnixNano()
    r := rand.New(rand.NewSource(seed))
    return r.Float64() * 10
}

// getHEFTSchedulingDecision 检查Pod是否有HEFT预调度决策
func getHEFTSchedulingDecision(pod *v1.Pod) (string, bool) {
    if pod.Annotations == nil {
        return "", false
    }
    
    // 检查是否已经由HEFT调度器预调度
    targetNode, exists := pod.Annotations["heft.scheduler/target-node"]
    if !exists {
        return "", false
    }
    
    // 检查是否标记为已调度
    scheduled, exists := pod.Annotations["heft.scheduler/scheduled"]
    if !exists || scheduled != "true" {
        return "", false
    }
    
    return targetNode, true
}

// getTaskCostFromPod 从Pod的annotation中获取任务计算量
func getTaskCostFromPod(pod *v1.Pod) float64 {
    if pod.Annotations == nil {
        return 100.0 // 默认值
    }
    
    if taskCostStr, exists := pod.Annotations["heft.scheduler/task-cost"]; exists {
        if taskCost, err := strconv.ParseFloat(taskCostStr, 64); err == nil {
            return taskCost
        }
    }
    
    return 100.0 // 默认任务计算量
}

// getCPUWeightFromPod 从Pod的CPU资源请求计算权重
func getCPUWeightFromPod(pod *v1.Pod) float64 {
    if len(pod.Spec.Containers) == 0 {
        return 0.0
    }
    
    var totalCPUWeight float64
    for _, container := range pod.Spec.Containers {
        if container.Resources.Requests != nil {
            if cpuRequest, exists := container.Resources.Requests[v1.ResourceCPU]; exists {
                // 将CPU请求转换为毫核，然后转换为权重
                cpuMillis := cpuRequest.MilliValue()
                totalCPUWeight += float64(cpuMillis) / 10.0 // 100m CPU = 10权重
            }
        }
    }
    
    return totalCPUWeight
}

// getMemoryWeightFromPod 从Pod的内存资源请求计算权重
func getMemoryWeightFromPod(pod *v1.Pod) float64 {
    if len(pod.Spec.Containers) == 0 {
        return 0.0
    }
    
    var totalMemoryWeight float64
    for _, container := range pod.Spec.Containers {
        if container.Resources.Requests != nil {
            if memRequest, exists := container.Resources.Requests[v1.ResourceMemory]; exists {
                // 将内存请求转换为GB，然后转换为权重
                memBytes := memRequest.Value()
                memGB := float64(memBytes) / (1024 * 1024 * 1024)
                totalMemoryWeight += memGB * 2.0 // 1GB内存 = 2权重
            }
        }
    }
    
    return totalMemoryWeight
}

// New 插件注册入口
func New(ctx context.Context, obj runtime.Object, handle framework.Handle) (framework.Plugin, error) {
    return &HEFT{handle: handle}, nil
}
