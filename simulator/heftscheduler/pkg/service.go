package pkg

import (
	"context"
	"fmt"
	"strconv"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
)

// HEFTSchedulerService HEFT调度器服务
type HEFTSchedulerService struct {
	client    kubernetes.Interface
	scheduler *HEFTScheduler
	config    *HEFTSchedulerConfig
}

// NewHEFTSchedulerService 创建HEFT调度器服务
func NewHEFTSchedulerService(client kubernetes.Interface, config *HEFTSchedulerConfig) *HEFTSchedulerService {
	return &HEFTSchedulerService{
		client:    client,
		scheduler: NewHEFTScheduler(config),
		config:    config,
	}
}

// ProcessPendingPods 处理待调度的Pods
func (s *HEFTSchedulerService) ProcessPendingPods(ctx context.Context) (*BatchSchedulingResponse, error) {
	klog.InfoS("开始处理待调度的Pods")
	
	// 获取待调度的Pods
	pendingPods, err := s.getPendingPods(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取待调度Pods失败: %v", err)
	}
	
	if len(pendingPods) == 0 {
		klog.InfoS("没有待调度的Pods")
		return &BatchSchedulingResponse{
			Success:   true,
			Decisions: []SchedulingDecision{},
			Timestamp: Now(),
		}, nil
	}
	
	// 获取可用节点
	availableNodes, err := s.getAvailableNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取可用节点失败: %v", err)
	}
	
	// 转换为HEFT任务和节点信息
	tasks := s.convertPodsToTasks(pendingPods)
	nodes := s.convertNodesToNodeInfo(availableNodes)
	
	// 执行HEFT调度
	request := &BatchSchedulingRequest{
		Tasks: tasks,
		Nodes: nodes,
	}
	
	response, err := s.scheduler.Schedule(request)
	if err != nil {
		return nil, fmt.Errorf("HEFT调度失败: %v", err)
	}
	
	klog.InfoS("HEFT调度完成", 
		"调度决策数", len(response.Decisions),
		"总完成时间", response.Result.Makespan,
		"效率", response.Result.Efficiency)
	
	return response, nil
}

// ApplySchedulingDecisions 应用调度决策
func (s *HEFTSchedulerService) ApplySchedulingDecisions(ctx context.Context, decisions []SchedulingDecision) error {
	klog.InfoS("开始应用调度决策", "决策数量", len(decisions))
	
	for _, decision := range decisions {
		err := s.applySchedulingDecision(ctx, &decision)
		if err != nil {
			klog.ErrorS(err, "应用调度决策失败", 
				"Pod", decision.PodName, 
				"Namespace", decision.PodNamespace,
				"Node", decision.NodeName)
			// 继续处理其他决策，不因单个失败而中断
			continue
		}
		
		klog.InfoS("调度决策应用成功",
			"Pod", decision.PodName,
			"Namespace", decision.PodNamespace, 
			"Node", decision.NodeName)
	}
	
	return nil
}

// getPendingPods 获取待调度的Pods
func (s *HEFTSchedulerService) getPendingPods(ctx context.Context) ([]v1.Pod, error) {
	// 获取所有Pods
	podList, err := s.client.CoreV1().Pods("").List(ctx, metav1.ListOptions{
		FieldSelector: "spec.nodeName=",  // 没有绑定到节点的Pod
	})
	if err != nil {
		return nil, err
	}
	
	var pendingPods []v1.Pod
	for _, pod := range podList.Items {
		// 过滤出Pending状态且有HEFT注解的Pod
		if pod.Status.Phase == v1.PodPending && s.hasHEFTAnnotations(&pod) {
			pendingPods = append(pendingPods, pod)
		}
	}
	
	klog.InfoS("发现待调度Pods", "数量", len(pendingPods))
	return pendingPods, nil
}

// getAvailableNodes 获取可用节点
func (s *HEFTSchedulerService) getAvailableNodes(ctx context.Context) ([]v1.Node, error) {
	nodeList, err := s.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	
	var availableNodes []v1.Node
	for _, node := range nodeList.Items {
		// 过滤可调度的节点
		if s.isNodeSchedulable(&node) {
			availableNodes = append(availableNodes, node)
		}
	}
	
	klog.InfoS("发现可用节点", "数量", len(availableNodes))
	return availableNodes, nil
}

// hasHEFTAnnotations 检查Pod是否有HEFT相关注解
func (s *HEFTSchedulerService) hasHEFTAnnotations(pod *v1.Pod) bool {
	if pod.Annotations == nil {
		return false
	}
	
	// 检查是否有HEFT相关的注解
	_, hasTaskCost := pod.Annotations["heft.scheduler/task-cost"]
	_, hasSchedulerName := pod.Annotations["scheduler-name"]
	
	// 如果指定了调度器名称，检查是否是HEFT调度器
	if hasSchedulerName {
		return pod.Annotations["scheduler-name"] == "heft-scheduler"
	}
	
	return hasTaskCost
}

// isNodeSchedulable 检查节点是否可调度
func (s *HEFTSchedulerService) isNodeSchedulable(node *v1.Node) bool {
	// 检查节点是否Ready
	for _, condition := range node.Status.Conditions {
		if condition.Type == v1.NodeReady && condition.Status == v1.ConditionTrue {
			return true
		}
	}
	return false
}

// convertPodsToTasks 将Pods转换为HEFT任务信息
func (s *HEFTSchedulerService) convertPodsToTasks(pods []v1.Pod) []TaskInfo {
	var tasks []TaskInfo
	
	for _, pod := range pods {
		task := TaskInfo{
			Pod:              &pod,
			TaskID:           string(pod.UID),
			ComputationCost:  s.extractTaskCost(&pod),
			Deadline:         s.extractDeadline(&pod),
			EstimatedRuntime: s.extractEstimatedRuntime(&pod),
			Dependencies:     s.extractDependencies(&pod),
		}
		
		// 计算资源请求
		cpuRequest, memoryRequest := s.calculateResourceRequests(&pod)
		task.CPURequest = cpuRequest
		task.MemoryRequest = memoryRequest
		
		tasks = append(tasks, task)
	}
	
	return tasks
}

// convertNodesToNodeInfo 将Nodes转换为HEFT节点信息
func (s *HEFTSchedulerService) convertNodesToNodeInfo(nodes []v1.Node) []NodeInfo {
	var nodeInfos []NodeInfo
	
	for _, node := range nodes {
		nodeInfo := NodeInfo{
			Node:           nil, // 暂时设为nil，或者创建NodePerformanceProfile
			NodeID:         string(node.UID),
			ComputePower:   s.extractComputePower(&node),
			NetworkLatency: s.extractNetworkLatency(&node),
		}
		
		// 计算节点容量
		cpuCapacity, memoryCapacity := s.getNodeCapacity(&node)
		nodeInfo.CPUCapacity = cpuCapacity
		nodeInfo.MemoryCapacity = memoryCapacity
		
		// 计算已分配资源（这里简化处理）
		nodeInfo.CPUAllocated = 0
		nodeInfo.MemoryAllocated = 0
		nodeInfo.ScheduledTasks = []ScheduledTask{}
		
		nodeInfos = append(nodeInfos, nodeInfo)
	}
	
	return nodeInfos
}

// extractTaskCost 从Pod注解中提取任务计算成本
func (s *HEFTSchedulerService) extractTaskCost(pod *v1.Pod) float64 {
	if pod.Annotations == nil {
		return 100.0 // 默认值
	}
	
	if costStr, exists := pod.Annotations["heft.scheduler/task-cost"]; exists {
		if cost, err := strconv.ParseFloat(costStr, 64); err == nil {
			return cost
		}
	}
	
	return 100.0
}

// extractDeadline 从Pod注解中提取截止时间
func (s *HEFTSchedulerService) extractDeadline(pod *v1.Pod) time.Duration {
	if pod.Annotations == nil {
		return 300 * time.Second // 默认5分钟
	}
	
	if deadlineStr, exists := pod.Annotations["heft.scheduler/deadline"]; exists {
		if deadline, err := time.ParseDuration(deadlineStr + "s"); err == nil {
			return deadline
		}
	}
	
	return 300 * time.Second
}

// extractEstimatedRuntime 从Pod注解中提取预估执行时间
func (s *HEFTSchedulerService) extractEstimatedRuntime(pod *v1.Pod) time.Duration {
	if pod.Annotations == nil {
		return 60 * time.Second // 默认1分钟
	}
	
	if runtimeStr, exists := pod.Annotations["heft.scheduler/estimated-runtime"]; exists {
		if runtime, err := time.ParseDuration(runtimeStr + "s"); err == nil {
			return runtime
		}
	}
	
	return 60 * time.Second
}

// extractDependencies 从Pod注解中提取依赖关系
func (s *HEFTSchedulerService) extractDependencies(pod *v1.Pod) []string {
	// 这里简化处理，实际可以通过注解或标签定义依赖关系
	return []string{}
}

// calculateResourceRequests 计算Pod的资源请求
func (s *HEFTSchedulerService) calculateResourceRequests(pod *v1.Pod) (int64, int64) {
	var totalCPU, totalMemory int64
	
	for _, container := range pod.Spec.Containers {
		if container.Resources.Requests != nil {
			if cpu, exists := container.Resources.Requests[v1.ResourceCPU]; exists {
				totalCPU += cpu.MilliValue()
			}
			if memory, exists := container.Resources.Requests[v1.ResourceMemory]; exists {
				totalMemory += memory.Value()
			}
		}
	}
	
	return totalCPU, totalMemory
}

// extractComputePower 从Node标签中提取计算能力
func (s *HEFTSchedulerService) extractComputePower(node *v1.Node) float64 {
	if node.Labels == nil {
		return 1.0 // 默认计算能力
	}
	
	if powerStr, exists := node.Labels["heft.scheduler/compute-power"]; exists {
		if power, err := strconv.ParseFloat(powerStr, 64); err == nil {
			return power
		}
	}
	
	// 根据节点规格估算计算能力
	if cpu, exists := node.Status.Capacity[v1.ResourceCPU]; exists {
		cpuCount := cpu.MilliValue() / 1000
		return float64(cpuCount) * 0.5 // 简化的计算能力估算
	}
	
	return 1.0
}

// extractNetworkLatency 从Node标签中提取网络延迟
func (s *HEFTSchedulerService) extractNetworkLatency(node *v1.Node) float64 {
	if node.Labels == nil {
		return 5.0 // 默认网络延迟
	}
	
	if latencyStr, exists := node.Labels["heft.scheduler/network-latency"]; exists {
		if latency, err := strconv.ParseFloat(latencyStr, 64); err == nil {
			return latency
		}
	}
	
	return 5.0
}

// getNodeCapacity 获取节点资源容量
func (s *HEFTSchedulerService) getNodeCapacity(node *v1.Node) (int64, int64) {
	var cpuCapacity, memoryCapacity int64
	
	if cpu, exists := node.Status.Capacity[v1.ResourceCPU]; exists {
		cpuCapacity = cpu.MilliValue()
	}
	
	if memory, exists := node.Status.Capacity[v1.ResourceMemory]; exists {
		memoryCapacity = memory.Value()
	}
	
	return cpuCapacity, memoryCapacity
}

// applySchedulingDecision 应用单个调度决策
func (s *HEFTSchedulerService) applySchedulingDecision(ctx context.Context, decision *SchedulingDecision) error {
	// 获取Pod
	pod, err := s.client.CoreV1().Pods(decision.PodNamespace).Get(ctx, decision.PodName, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("获取Pod失败: %v", err)
	}
	
	// 添加HEFT调度注解
	if pod.Annotations == nil {
		pod.Annotations = make(map[string]string)
	}
	
	for key, value := range decision.Annotations {
		pod.Annotations[key] = value
	}
	
	// 设置调度结果注解，供底层调度器使用
	pod.Annotations["heft.scheduler/target-node"] = decision.NodeName
	pod.Annotations["heft.scheduler/scheduled"] = "true"
	
	// 更新Pod
	_, err = s.client.CoreV1().Pods(decision.PodNamespace).Update(ctx, pod, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("更新Pod注解失败: %v", err)
	}
	
	return nil
}
