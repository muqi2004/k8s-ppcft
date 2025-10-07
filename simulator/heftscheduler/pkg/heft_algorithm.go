package pkg

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"
)

// HEFTScheduler HEFT调度算法实现
type HEFTScheduler struct {
	config *HEFTSchedulerConfig
}

// NewHEFTScheduler 创建新的HEFT调度器
func NewHEFTScheduler(config *HEFTSchedulerConfig) *HEFTScheduler {
	return &HEFTScheduler{
		config: config,
	}
}

// Schedule 执行两阶段HEFT调度
func (h *HEFTScheduler) Schedule(request *BatchSchedulingRequest) (*BatchSchedulingResponse, error) {
	klog.InfoS("开始执行两阶段HEFT调度", "任务数量", len(request.Tasks), "节点数量", len(request.Nodes))
	
	// 阶段1: 任务优先级排序
	prioritizedTasks, err := h.priorityRankingPhase(request.Tasks)
	if err != nil {
		return &BatchSchedulingResponse{
			Success: false,
			Error:   fmt.Sprintf("优先级排序阶段失败: %v", err),
		}, err
	}
	
	// 阶段2: 处理器选择
	scheduleResult, err := h.processorSelectionPhase(prioritizedTasks, request.Nodes)
	if err != nil {
		return &BatchSchedulingResponse{
			Success: false,
			Error:   fmt.Sprintf("处理器选择阶段失败: %v", err),
		}, err
	}
	
	// 生成调度决策
	decisions := h.generateSchedulingDecisions(scheduleResult)
	
	return &BatchSchedulingResponse{
		Success:   true,
		Result:    scheduleResult,
		Decisions: decisions,
		Timestamp: Now(),
	}, nil
}

// priorityRankingPhase 阶段1: 任务优先级排序
func (h *HEFTScheduler) priorityRankingPhase(tasks []TaskInfo) ([]TaskInfo, error) {
	klog.InfoS("执行阶段1: 任务优先级排序")
	
	// 计算每个任务的优先级
	for i := range tasks {
		tasks[i].Priority = h.calculateTaskPriority(&tasks[i], tasks)
	}
	
	// 按优先级降序排序（优先级越高越先调度）
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Priority > tasks[j].Priority
	})
	
	klog.InfoS("任务优先级排序完成", "最高优先级", tasks[0].Priority, "最低优先级", tasks[len(tasks)-1].Priority)
	
	return tasks, nil
}

// calculateTaskPriority 计算任务优先级（考虑关键路径和截止时间）
func (h *HEFTScheduler) calculateTaskPriority(task *TaskInfo, allTasks []TaskInfo) float64 {
	// 基础优先级 = 计算成本权重
	basePriority := task.ComputationCost
	
	// 截止时间权重（截止时间越短，优先级越高）
	deadlineWeight := 1000.0 / float64(task.Deadline.Seconds())
	
	// 资源需求权重
	resourceWeight := float64(task.CPURequest)/1000.0 + float64(task.MemoryRequest)/(1024*1024*1024)
	
	// 依赖关系权重（被依赖的任务优先级更高）
	dependencyWeight := h.calculateDependencyWeight(task.TaskID, allTasks)
	
	// 综合优先级计算
	priority := basePriority*0.3 + deadlineWeight*0.4 + resourceWeight*0.2 + dependencyWeight*0.1
	
	klog.V(4).InfoS("计算任务优先级", 
		"任务ID", task.TaskID,
		"基础优先级", basePriority,
		"截止时间权重", deadlineWeight,
		"资源权重", resourceWeight,
		"依赖权重", dependencyWeight,
		"最终优先级", priority)
	
	return priority
}

// calculateDependencyWeight 计算依赖关系权重
func (h *HEFTScheduler) calculateDependencyWeight(taskID string, allTasks []TaskInfo) float64 {
	dependentCount := 0
	for _, task := range allTasks {
		for _, dep := range task.Dependencies {
			if dep == taskID {
				dependentCount++
			}
		}
	}
	return float64(dependentCount) * 10.0
}

// processorSelectionPhase 阶段2: 处理器选择
func (h *HEFTScheduler) processorSelectionPhase(tasks []TaskInfo, nodes []NodeInfo) (*HEFTScheduleResult, error) {
	klog.InfoS("执行阶段2: 处理器选择")
	
	var taskSchedules []TaskSchedule
	nodeSchedules := make([]NodeInfo, len(nodes))
	copy(nodeSchedules, nodes)
	
	// 为每个任务选择最优节点
	for _, task := range tasks {
		bestSchedule, err := h.selectBestProcessor(&task, nodeSchedules)
		if err != nil {
			return nil, fmt.Errorf("为任务 %s 选择处理器失败: %v", task.TaskID, err)
		}
		
		// 更新节点状态
		nodeIndex := h.findNodeIndex(nodeSchedules, bestSchedule.NodeID)
		if nodeIndex >= 0 {
			h.updateNodeSchedule(&nodeSchedules[nodeIndex], bestSchedule)
		}
		
		taskSchedules = append(taskSchedules, *bestSchedule)
		
		klog.V(3).InfoS("任务调度完成",
			"任务ID", task.TaskID,
			"节点", bestSchedule.NodeName,
			"开始时间", bestSchedule.ScheduledStart,
			"结束时间", bestSchedule.ScheduledFinish)
	}
	
	// 计算makespan（总完成时间）
	makespan := h.calculateMakespan(taskSchedules)
	efficiency := h.calculateEfficiency(taskSchedules, nodeSchedules)
	
	result := &HEFTScheduleResult{
		TaskSchedules: taskSchedules,
		Makespan:      makespan,
		Efficiency:    efficiency,
		CreatedAt:     Now(),
	}
	
	klog.InfoS("处理器选择阶段完成",
		"调度任务数", len(taskSchedules),
		"总完成时间", makespan,
		"调度效率", efficiency)
	
	return result, nil
}

// selectBestProcessor 为任务选择最优处理器
func (h *HEFTScheduler) selectBestProcessor(task *TaskInfo, nodes []NodeInfo) (*TaskSchedule, error) {
	var bestSchedule *TaskSchedule
	minEFT := math.MaxFloat64
	
	for i, node := range nodes {
		// 检查资源约束
		if !h.checkResourceConstraints(task, &node) {
			continue
		}
		
		// 计算在该节点上的EFT
		eft, startTime, finishTime := h.calculateEFT(task, &node)
		
		if eft < minEFT {
			minEFT = eft
			bestSchedule = &TaskSchedule{
				TaskID:          task.TaskID,
				PodName:         task.Pod.Name,
				PodNamespace:    task.Pod.Namespace,
				NodeID:          fmt.Sprintf("%d", i),
				NodeName:        node.NodeID,
				Priority:        task.Priority,
				EarliestStart:   startTime,
				EarliestFinish:  finishTime,
				ScheduledStart:  startTime,
				ScheduledFinish: finishTime,
				ExecutionTime:   finishTime.Sub(startTime),
			}
		}
	}
	
	if bestSchedule == nil {
		return nil, fmt.Errorf("没有找到满足资源要求的节点")
	}
	
	return bestSchedule, nil
}

// calculateEFT 计算最早完成时间
func (h *HEFTScheduler) calculateEFT(task *TaskInfo, node *NodeInfo) (float64, time.Time, time.Time) {
	// 计算执行时间
	executionTime := time.Duration(float64(task.ComputationCost)/node.ComputePower) * time.Second
	
	// 找到最早可开始时间（考虑依赖和节点空闲时间）
	earliestStart := h.findEarliestStartTime(task, node)
	
	// 计算完成时间
	finishTime := earliestStart.Add(executionTime)
	
	// EFT = 完成时间的时间戳值（用于比较）
	eft := float64(finishTime.Unix())
	
	return eft, earliestStart, finishTime
}

// findEarliestStartTime 找到最早开始时间
func (h *HEFTScheduler) findEarliestStartTime(task *TaskInfo, node *NodeInfo) time.Time {
	now := time.Now()
	
	// 考虑节点上已有任务的结束时间
	latestEndTime := now
	for _, scheduledTask := range node.ScheduledTasks {
		if scheduledTask.EndTime.After(latestEndTime) {
			latestEndTime = scheduledTask.EndTime
		}
	}
	
	return latestEndTime
}

// checkResourceConstraints 检查资源约束
func (h *HEFTScheduler) checkResourceConstraints(task *TaskInfo, node *NodeInfo) bool {
	// 检查CPU约束
	if node.CPUAllocated+task.CPURequest > node.CPUCapacity {
		return false
	}
	
	// 检查内存约束
	if node.MemoryAllocated+task.MemoryRequest > node.MemoryCapacity {
		return false
	}
	
	return true
}

// updateNodeSchedule 更新节点调度状态
func (h *HEFTScheduler) updateNodeSchedule(node *NodeInfo, schedule *TaskSchedule) {
	// 添加调度任务
	taskID, _ := strconv.Atoi(schedule.TaskID) // 将string转换为int
	scheduledTask := ScheduledTask{
		TaskID:    taskID,
		StartTime: schedule.ScheduledStart,
		EndTime:   schedule.ScheduledFinish,
		Duration:  schedule.ExecutionTime,
	}
	
	node.ScheduledTasks = append(node.ScheduledTasks, scheduledTask)
	
	// 更新资源分配（这里简化处理，实际应该考虑时间窗口）
	// node.CPUAllocated += task.CPURequest
	// node.MemoryAllocated += task.MemoryRequest
}

// calculateMakespan 计算总完成时间
func (h *HEFTScheduler) calculateMakespan(schedules []TaskSchedule) time.Duration {
	if len(schedules) == 0 {
		return 0
	}
	
	latestFinish := schedules[0].ScheduledFinish
	for _, schedule := range schedules {
		if schedule.ScheduledFinish.After(latestFinish) {
			latestFinish = schedule.ScheduledFinish
		}
	}
	
	return latestFinish.Sub(time.Now())
}

// calculateEfficiency 计算调度效率
func (h *HEFTScheduler) calculateEfficiency(taskSchedules []TaskSchedule, nodeSchedules []NodeInfo) float64 {
	if len(taskSchedules) == 0 || len(nodeSchedules) == 0 {
		return 0.0
	}
	
	// 简化的效率计算：平均负载 / 最大负载
	totalLoad := 0.0
	maxLoad := 0.0
	
	for _, node := range nodeSchedules {
		nodeLoad := float64(len(node.ScheduledTasks))
		totalLoad += nodeLoad
		if nodeLoad > maxLoad {
			maxLoad = nodeLoad
		}
	}
	
	if maxLoad == 0 {
		return 1.0
	}
	
	avgLoad := totalLoad / float64(len(nodeSchedules))
	return avgLoad / maxLoad
}

// generateSchedulingDecisions 生成调度决策
func (h *HEFTScheduler) generateSchedulingDecisions(result *HEFTScheduleResult) []SchedulingDecision {
	var decisions []SchedulingDecision
	
	for _, schedule := range result.TaskSchedules {
		decision := SchedulingDecision{
			PodName:      schedule.PodName,
			PodNamespace: schedule.PodNamespace,
			NodeName:     schedule.NodeName,
			Priority:     int32(schedule.Priority),
			Annotations: map[string]string{
				"heft.scheduler/scheduled-start": schedule.ScheduledStart.Format(time.RFC3339),
				"heft.scheduler/scheduled-finish": schedule.ScheduledFinish.Format(time.RFC3339),
				"heft.scheduler/execution-time": schedule.ExecutionTime.String(),
				"heft.scheduler/task-priority": fmt.Sprintf("%.2f", schedule.Priority),
			},
		}
		
		decisions = append(decisions, decision)
	}
	
	return decisions
}

// findNodeIndex 根据NodeID查找节点索引
func (h *HEFTScheduler) findNodeIndex(nodes []NodeInfo, nodeID string) int {
	for i, node := range nodes {
		if node.NodeID == nodeID {
			return i
		}
	}
	return -1
}

// Now 获取当前时间（用于测试时可以mock）
func Now() metav1.Time {
	return metav1.NewTime(time.Now())
}
