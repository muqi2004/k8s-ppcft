package pkg

import (
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)

// DAGScheduler DAG任务调度器
type DAGScheduler struct {
	nodes     []NodePerformanceProfile
	algorithm string
}

// NewDAGScheduler 创建DAG调度器
func NewDAGScheduler(nodes []NodePerformanceProfile, algorithm string) *DAGScheduler {
	return &DAGScheduler{
		nodes:     nodes,
		algorithm: algorithm,
	}
}

// ScheduleDAG 根据指定算法调度DAG任务
func (s *DAGScheduler) ScheduleDAG(tasks []DAGTask) (*DAGScheduleResult, error) {
	algorithm := strings.ToUpper(s.algorithm) // 转换为大写比较
	// 写入调试文件来验证代码执行
	debugFile, _ := os.Create("/tmp/debug_algorithm.txt")
	if debugFile != nil {
		debugFile.WriteString(fmt.Sprintf("算法选择: 原始='%s', 转换='%s', 任务数=%d\n", s.algorithm, algorithm, len(tasks)))
		debugFile.Close()
	}
	fmt.Printf("=== [DEBUG] 算法选择开始 ===\n")
	fmt.Printf("[DEBUG] 原始算法名称: '%s'\n", s.algorithm)
	fmt.Printf("[DEBUG] 转换后算法名称: '%s'\n", algorithm)
	fmt.Printf("[DEBUG] 任务数量: %d\n", len(tasks))
	log.Printf("=== 算法选择 ===")
	log.Printf("原始算法名称: '%s'", s.algorithm)
	log.Printf("转换后算法名称: '%s'", algorithm)
	log.Printf("任务数量: %d", len(tasks))
	log.Printf("ALGORITHM_SELECTION_DEBUG: 算法选择，输入='%s'，转换后='%s'", s.algorithm, algorithm)
	switch algorithm {
	case "HEFT":
		log.Printf("ALGORITHM_SELECTION_DEBUG: 匹配HEFT分支")
		return s.scheduleWithHEFT(tasks)
	case "PEFT":
		log.Printf("ALGORITHM_SELECTION_DEBUG: 匹配PEFT分支")
		return s.scheduleWithPEFT(tasks)
	case "PPCFT":
		log.Printf("ALGORITHM_SELECTION_DEBUG: 匹配PPCFT分支")
		return s.scheduleWithPPCFT(tasks)
	default:
		log.Printf("ALGORITHM_SELECTION_DEBUG: 匹配默认分支，算法='%s'", algorithm)
		return s.scheduleWithHEFT(tasks) // 默认使用HEFT
	}
}

// scheduleWithHEFT 使用HEFT算法调度DAG任务
func (s *DAGScheduler) scheduleWithHEFT(tasks []DAGTask) (*DAGScheduleResult, error) {
	startTime := time.Now()

	// 第一阶段：计算任务优先级
	err := s.calculateTaskPriorities(tasks)
	if err != nil {
		return nil, fmt.Errorf("计算任务优先级失败: %v", err)
	}

	// 按优先级排序任务
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].Priority > sortedTasks[j].Priority
	})

	// 第二阶段：任务调度
	nodeSchedules, err := s.scheduleTasksToNodes(sortedTasks)
	if err != nil {
		return nil, fmt.Errorf("任务调度失败: %v", err)
	}

	// 展平调度结果
	var allSchedules []DAGTaskSchedule
	for _, schedules := range nodeSchedules {
		allSchedules = append(allSchedules, schedules...)
	}

	// 计算调度指标
	makespan := s.calculateMakespan(allSchedules)
	criticalPath := s.findCriticalPath(tasks, allSchedules)
	avgUtilization := s.calculateAverageUtilization(allSchedules)

	result := &DAGScheduleResult{
		Tasks:              allSchedules,
		Makespan:           makespan,
		CriticalPath:       criticalPath,
		AverageUtilization: avgUtilization,
		SchedulingTime:     time.Since(startTime),
		CreatedAt:          time.Now(),
	}

	return result, nil
}

// calculateTaskPriorities 计算任务优先级（向上排序值）
// 使用拓扑排序确保正确的计算顺序
func (s *DAGScheduler) calculateTaskPriorities(tasks []DAGTask) error {
	taskMap := make(map[int]*DAGTask)
	for i := range tasks {
		taskMap[tasks[i].TaskID] = &tasks[i]
		// 初始化RankUp为0，表示未计算
		tasks[i].RankUp = 0
	}

	// 使用拓扑排序的方式计算rank_up（从出口任务开始）
	err := s.calculateRankUpTopological(tasks, taskMap)
	if err != nil {
		return err
	}

	// 设置优先级
	for i := range tasks {
		tasks[i].Priority = tasks[i].RankUp
	}

	return nil
}

// calculateRankUpTopological 使用拓扑排序计算rank_up（仿照Python版本的正确实现）
func (s *DAGScheduler) calculateRankUpTopological(tasks []DAGTask, taskMap map[int]*DAGTask) error {
	log.Printf("[HEFT] 开始拓扑排序计算rank_up")

	// 1. 找到所有出口任务（没有后继的任务）
	exitTasks := []int{}
	for _, task := range tasks {
		successors := s.findSuccessors(task.TaskID, taskMap)
		if len(successors) == 0 {
			exitTasks = append(exitTasks, task.TaskID)
		}
	}

	log.Printf("[HEFT] 找到 %d 个出口任务: %v", len(exitTasks), exitTasks)

	// 2. 初始化出口任务的rank_up值
	for _, exitTaskID := range exitTasks {
		exitTask := taskMap[exitTaskID]
		avgExecTime := s.calculateAverageExecutionTime(exitTask)
		exitTask.RankUp = avgExecTime
		log.Printf("[HEFT] 出口任务 %d rank_up = %.4f", exitTaskID, avgExecTime)
	}

	// 3. 使用队列进行BFS遍历（从出口任务的前驱开始）
	visitQueue := []int{}
	for _, exitTaskID := range exitTasks {
		predecessors := s.findPredecessors(exitTaskID, taskMap)
		for _, predID := range predecessors {
			// 避免重复添加
			found := false
			for _, queuedID := range visitQueue {
				if queuedID == predID {
					found = true
					break
				}
			}
			if !found {
				visitQueue = append(visitQueue, predID)
			}
		}
	}

	log.Printf("[HEFT] 初始队列包含 %d 个前驱任务", len(visitQueue))

	// 4. BFS遍历计算rank_up
	maxIterations := len(tasks) * len(tasks) // 防止无限循环
	iteration := 0

	for len(visitQueue) > 0 && iteration < maxIterations {
		iteration++

		// 取出队列中的第一个任务
		currentTaskID := visitQueue[0]
		visitQueue = visitQueue[1:]

		currentTask := taskMap[currentTaskID]

		// 检查是否可以处理（所有后继任务都已计算过rank_up）
		if !s.canTaskBeProcessedForRankUp(currentTask, taskMap) {
			// 如果不能处理，重新放入队列末尾
			visitQueue = append(visitQueue, currentTaskID)
			log.Printf("[HEFT] 任务 %d 后继未完成，重新排队", currentTaskID)
			continue
		}

		// 计算当前任务的rank_up
		avgExecTime := s.calculateAverageExecutionTime(currentTask)
		maxSuccessorRank := 0.0

		successors := s.findSuccessors(currentTaskID, taskMap)
		for _, successorID := range successors {
			successor := taskMap[successorID]

			// 计算通信成本
			commCost := 0.0
			// 修复：通信数据存储在后继任务的CommunicationData中
			if commData, exists := successor.CommunicationData[currentTaskID]; exists {
				commCost = s.calculateAverageCommunicationTime(commData)
				log.Printf("[HEFT] 任务 %d->%d: 数据量=%.2fMB, 通信成本=%.4f",
					currentTaskID, successorID, commData, commCost)
			} else {
				log.Printf("[HEFT] 任务 %d->%d: 无通信数据, 通信成本=%.4f",
					currentTaskID, successorID, commCost)
			}

			totalRank := successor.RankUp + commCost
			if totalRank > maxSuccessorRank {
				maxSuccessorRank = totalRank
			}
		}

		currentTask.RankUp = avgExecTime + maxSuccessorRank
		log.Printf("[HEFT] 任务 %d rank_up = %.4f (执行时间: %.4f + 后继最大值: %.4f [后继rank_up + 通信成本])",
			currentTaskID, currentTask.RankUp, avgExecTime, maxSuccessorRank)

		// 将当前任务的前驱加入队列
		predecessors := s.findPredecessors(currentTaskID, taskMap)
		for _, predID := range predecessors {
			// 检查是否已在队列中
			found := false
			for _, queuedID := range visitQueue {
				if queuedID == predID {
					found = true
					break
				}
			}
			// 检查是否已计算过
			if !found && taskMap[predID].RankUp == 0 {
				visitQueue = append(visitQueue, predID)
			}
		}
	}

	if iteration >= maxIterations {
		return fmt.Errorf("rank_up计算可能存在循环依赖，超过最大迭代次数")
	}

	// 5. 验证所有任务都已计算
	for _, task := range tasks {
		if task.RankUp == 0 {
			log.Printf("[WARNING] 任务 %d 的rank_up未被计算，使用默认值", task.TaskID)
			task.RankUp = s.calculateAverageExecutionTime(&task)
		}
	}

	log.Printf("[HEFT] rank_up计算完成，共迭代 %d 次", iteration)
	return nil
}

// canTaskBeProcessedForRankUp 检查任务是否可以计算rank_up（所有后继任务都已计算）
func (s *DAGScheduler) canTaskBeProcessedForRankUp(task *DAGTask, taskMap map[int]*DAGTask) bool {
	successors := s.findSuccessors(task.TaskID, taskMap)

	for _, successorID := range successors {
		successor := taskMap[successorID]
		if successor.RankUp == 0 {
			return false // 后继任务未计算
		}
	}

	return true // 所有后继任务都已计算
}

// calculateRankUp 计算向上排序值
func (s *DAGScheduler) calculateRankUp(task *DAGTask, taskMap map[int]*DAGTask) float64 {
	if task.RankUp != 0 {
		return task.RankUp // 已经计算过
	}

	// 计算平均执行时间
	avgExecutionTime := s.calculateAverageExecutionTime(task)

	// 如果是出口任务（没有后继任务），rank_up = avgExecutionTime
	successors := s.findSuccessors(task.TaskID, taskMap)
	if len(successors) == 0 {
		task.RankUp = avgExecutionTime
		return task.RankUp
	}

	// 计算所有后继任务的最大值
	maxSuccessorRank := 0.0
	for _, successorID := range successors {
		successor := taskMap[successorID]
		successorRank := s.calculateRankUp(successor, taskMap)

		// 加上通信成本
		commCost := 0.0
		// 修复：通信数据存储在后继任务的CommunicationData中
		if successor := taskMap[successorID]; successor != nil {
			if commData, exists := successor.CommunicationData[task.TaskID]; exists {
				commCost = s.calculateAverageCommunicationTime(commData)
			}
		}

		totalRank := successorRank + commCost
		if totalRank > maxSuccessorRank {
			maxSuccessorRank = totalRank
		}
	}

	task.RankUp = avgExecutionTime + maxSuccessorRank
	return task.RankUp
}

// calculateAverageExecutionTime 计算平均执行时间
func (s *DAGScheduler) calculateAverageExecutionTime(task *DAGTask) float64 {
	if len(s.nodes) == 0 {
		return task.ComputationCost // 默认值
	}

	totalTime := 0.0
	for _, node := range s.nodes {
		execTime := task.ComputationCost / node.ComputePower
		totalTime += execTime
	}

	return totalTime / float64(len(s.nodes))
}

// calculateAverageCommunicationTime 计算平均通信时间
func (s *DAGScheduler) calculateAverageCommunicationTime(dataSize float64) float64 {
	log.Printf("[HEFT] 计算平均通信时间: 数据量=%.2fMB", dataSize)
	if len(s.nodes) == 0 {
		log.Printf("[HEFT] 节点列表为空，使用默认带宽100MB/s")
		return dataSize / 100.0 // 默认带宽100MB/s
	}
	// 如果有网络矩阵，使用矩阵中的平均通信延迟
	if len(s.nodes) > 0 && len(s.nodes[0].NetworkMatrix) > 0 {
		totalLatency := 0.0
		pairCount := 0
		for i := 0; i < len(s.nodes); i++ {
			for j := 0; j < len(s.nodes); j++ {
				if i != j { // 不计算自己到自己的通信
					latency := s.nodes[i].NetworkMatrix[i][j]
					// 通信时间 = 数据大小 / 带宽 + 网络延迟
					commTime := dataSize/s.nodes[i].NetworkBandwidth + latency/1000.0 // 延迟转换为秒
					//log.Printf("[HEFT] 计算通信时间: 数据量=%.2fMB, 带宽=%.2fMB/s, 网络延迟=%.2fms, 通信时间=%.4fs", dataSize, s.nodes[i].NetworkBandwidth, latency, commTime)
					totalLatency += commTime
					pairCount++
				}
			}
		}

		if pairCount > 0 {
			return totalLatency / float64(pairCount)
		}
	}
	log.Printf("[HEFT] 使用默认带宽100MB/s计算平均通信时间")
	// 回退到原有逻辑
	totalTime := 0.0
	for _, node := range s.nodes {
		bandwidth := node.NetworkBandwidth
		if bandwidth == 0 {
			bandwidth = 100.0 // 默认带宽
		}
		commTime := dataSize / bandwidth
		totalTime += commTime
	}

	return totalTime / float64(len(s.nodes))
}

// calculateCommunicationTime 计算两个节点间的通信时间
func (s *DAGScheduler) calculateCommunicationTime(dataSize float64, fromNodeID, toNodeID string) time.Duration {
	// 如果是同一个节点，通信时间为0
	if fromNodeID == toNodeID {
		return 0
	}

	// 查找节点索引
	fromIndex := -1
	toIndex := -1
	for i, node := range s.nodes {
		if node.NodeID == fromNodeID {
			fromIndex = i
		}
		if node.NodeID == toNodeID {
			toIndex = i
		}
	}

	// 如果找不到节点或没有网络矩阵，使用默认计算
	if fromIndex == -1 || toIndex == -1 || len(s.nodes) == 0 || len(s.nodes[0].NetworkMatrix) == 0 {
		// 使用默认带宽计算
		bandwidth := 100.0 // 默认带宽100MB/s
		if fromIndex >= 0 && fromIndex < len(s.nodes) {
			bandwidth = s.nodes[fromIndex].NetworkBandwidth
			if bandwidth == 0 {
				bandwidth = 100.0
			}
		}
		return time.Duration(dataSize / bandwidth * float64(time.Second))
	}

	// 使用网络矩阵计算通信时间
	networkLatency := s.nodes[fromIndex].NetworkMatrix[fromIndex][toIndex] // 毫秒
	// 使用目标节点的带宽，因为数据是被目标节点接收的
	bandwidth := s.nodes[toIndex].NetworkBandwidth
	if bandwidth == 0 {
		bandwidth = 100.0 // 默认带宽
	}

	// 通信时间 = 数据传输时间 + 网络延迟
	transferTime := dataSize / bandwidth   // 秒
	latencyTime := networkLatency / 1000.0 // 毫秒转秒
	totalTime := transferTime + latencyTime

	return time.Duration(totalTime * float64(time.Second))
}

// findSuccessors 找到任务的后继任务
func (s *DAGScheduler) findSuccessors(taskID int, taskMap map[int]*DAGTask) []int {
	successors := []int{}
	for _, task := range taskMap {
		for _, depID := range task.Dependencies {
			if depID == taskID {
				successors = append(successors, task.TaskID)
				break
			}
		}
	}
	return successors
}

// scheduleTasksToNodes 将任务调度到节点
func (s *DAGScheduler) scheduleTasksToNodes(sortedTasks []DAGTask) ([][]DAGTaskSchedule, error) {
	// 添加非常明显的日志标记
	log.Printf("🚨🚨🚨 CRITICAL_DEBUG: scheduleTasksToNodes函数被调用！任务数量: %d 🚨🚨🚨", len(sortedTasks))

	nodeSchedules := make([][]DAGTaskSchedule, len(s.nodes)) // 每个节点的调度表
	taskScheduleMap := make(map[int]*DAGTaskSchedule)
	scheduledTasks := make(map[int]bool) // 跟踪已调度的任务

	baseTime := time.Now()

	// 创建就绪队列 - 只包含所有依赖都已调度的任务
	readyQueue := []DAGTask{}
	remainingTasks := make([]DAGTask, len(sortedTasks))
	copy(remainingTasks, sortedTasks)

	// 初始化就绪队列 - 添加没有依赖的任务
	for i := len(remainingTasks) - 1; i >= 0; i-- {
		task := remainingTasks[i]
		if len(task.Dependencies) == 0 {
			readyQueue = append(readyQueue, task)
			// 从剩余任务中移除
			remainingTasks = append(remainingTasks[:i], remainingTasks[i+1:]...)
		}
	}

	log.Printf("[HEFT] 初始就绪队列: %d个任务", len(readyQueue))

	// 主调度循环 - 只调度就绪队列中的任务
	for len(readyQueue) > 0 || len(remainingTasks) > 0 {
		if len(readyQueue) == 0 {
			// 如果就绪队列为空但还有剩余任务，说明存在循环依赖或其他问题
			log.Printf("[ERROR] 就绪队列为空但还有 %d 个未调度任务，可能存在循环依赖", len(remainingTasks))
			for _, task := range remainingTasks {
				log.Printf("[ERROR] 未调度任务 %d，依赖: %v", task.TaskID, task.Dependencies)
			}
			return nil, fmt.Errorf("无法继续调度，可能存在循环依赖")
		}

		// 从就绪队列中选择优先级最高的任务
		sort.Slice(readyQueue, func(i, j int) bool {
			return readyQueue[i].Priority > readyQueue[j].Priority
		})

		task := readyQueue[0]
		readyQueue = readyQueue[1:] // 从就绪队列中移除

		log.Printf("[HEFT] 调度任务 %d (优先级: %.2f)", task.TaskID, task.Priority)

		// 找到最优节点
		bestNode, bestStartTime, bestEndTime := s.findBestNode(task, nodeSchedules, taskScheduleMap, baseTime)

		// 创建调度记录
		schedule := DAGTaskSchedule{
			TaskID:       task.TaskID,
			TaskName:     task.Name,
			NodeID:       fmt.Sprintf("node-%d", bestNode),
			NodeName:     s.nodes[bestNode].NodeID,
			StartTime:    bestStartTime,
			EndTime:      bestEndTime,
			Duration:     bestEndTime.Sub(bestStartTime),
			Priority:     task.Priority,
			Dependencies: task.Dependencies,
			CPUUsage:     task.CPURequirement,
			MemoryUsage:  task.MemoryRequirement,
			GPUUsage:     task.GPURequirement,
		}

		// 计算通信时间和等待时间
		schedule.CommunicationTime, schedule.WaitTime = s.calculateTaskTimes(task, taskScheduleMap, bestStartTime)

		// 添加到节点调度表
		nodeSchedules[bestNode] = append(nodeSchedules[bestNode], schedule)
		taskScheduleMap[task.TaskID] = &nodeSchedules[bestNode][len(nodeSchedules[bestNode])-1]
		scheduledTasks[task.TaskID] = true

		log.Printf("[HEFT] 任务 %d 调度到节点 %s，时间: %s - %s",
			task.TaskID, s.nodes[bestNode].NodeID,
			bestStartTime.Format("15:04:05.000"), bestEndTime.Format("15:04:05.000"))

		// 按开始时间排序
		sort.Slice(nodeSchedules[bestNode], func(a, b int) bool {
			return nodeSchedules[bestNode][a].StartTime.Before(nodeSchedules[bestNode][b].StartTime)
		})

		// 检查剩余任务，将依赖已满足的任务加入就绪队列
		for i := len(remainingTasks) - 1; i >= 0; i-- {
			remainingTask := remainingTasks[i]

			// 检查所有依赖是否都已调度
			allDepsScheduled := true
			for _, depID := range remainingTask.Dependencies {
				if !scheduledTasks[depID] {
					allDepsScheduled = false
					break
				}
			}

			if allDepsScheduled {
				log.Printf("[HEFT] 任务 %d 依赖已满足，加入就绪队列", remainingTask.TaskID)
				readyQueue = append(readyQueue, remainingTask)
				// 从剩余任务中移除
				remainingTasks = append(remainingTasks[:i], remainingTasks[i+1:]...)
			}
		}
	}

	log.Printf("[HEFT] 调度完成，共调度 %d 个任务", len(scheduledTasks))
	return nodeSchedules, nil
}

// findBestNode 找到任务的最优节点
func (s *DAGScheduler) findBestNode(task DAGTask, nodeSchedules [][]DAGTaskSchedule,
	taskScheduleMap map[int]*DAGTaskSchedule, baseTime time.Time) (int, time.Time, time.Time) {

	log.Printf("[DEBUG] findBestNode: 为任务 %d (%s) 寻找最佳节点", task.TaskID, task.Name)
	log.Printf("[DEBUG] SCHEDULER_ALGORITHM_CHECK: 当前调度器算法='%s'", s.algorithm)

	// 检查节点数组是否为空
	if len(s.nodes) == 0 {
		log.Printf("[ERROR] 节点列表为空！无法调度任务 %d", task.TaskID)
		return 0, baseTime, baseTime.Add(time.Hour * 24)
	}

	bestNode := -1           // 初始化为-1表示还没有找到合适的节点
	minMetric := math.Inf(1) // 最小指标值
	minFinishTime := time.Time{}
	bestStartTime := time.Time{}

	for nodeIdx := range s.nodes {
		node := s.nodes[nodeIdx]

		// 🔥 关键修复：检查资源约束
		if !s.checkResourceConstraints(task, node) {
			log.Printf("[DEBUG] 节点 %d (%s) 资源不足: CPU需求=%d, GPU需求=%d, 节点GPU=%d",
				nodeIdx, node.NodeID, task.CPURequirement, task.GPURequirement, node.GPUCapacity)
			continue // 跳过资源不足的节点
		}

		startTime, finishTime := s.calculateTaskTimeOnNode(task, nodeIdx, nodeSchedules[nodeIdx],
			taskScheduleMap, baseTime)

		// 根据算法类型选择不同的衡量指标
		var metric float64
		var metricName string

		if strings.ToUpper(s.algorithm) == "PPCFT" {
			// PPCFT: 使用EFT_CCM = EFT + CCM
			// 使用相对于baseTime的秒数，而不是绝对时间
			eft := finishTime.Sub(baseTime).Seconds()

			ccmValue := 0.0
			if len(task.CCM) > nodeIdx {
				ccmValue = task.CCM[nodeIdx]
			}
			metric = eft + ccmValue
			metricName = "EFT_CCM"

			log.Printf("[DEBUG] 节点 %d (%s): EFT=%.4f, CCM=%.4f, EFT_CCM=%.4f",
				nodeIdx, s.nodes[nodeIdx].NodeID, eft, ccmValue, metric)
		} else if strings.ToUpper(s.algorithm) == "PEFT" {
			// PEFT: 使用EFT + OCT
			eft := finishTime.Sub(baseTime).Seconds()

			octValue := 0.0
			if len(task.OptimisticCostTable) > nodeIdx {
				octValue = task.OptimisticCostTable[nodeIdx]
			}
			metric = eft + octValue
			metricName = "EFT_OCT"

			log.Printf("[PEFT-METRIC] 任务%d 节点%d (%s): EFT=%.4f, OCT=%.4f, EFT_OCT=%.4f",
				task.TaskID, nodeIdx, s.nodes[nodeIdx].NodeID, eft, octValue, metric)
			fmt.Printf("[PEFT-METRIC] 任务%d 节点%d (%s): EFT=%.4f, OCT=%.4f, EFT_OCT=%.4f\n",
				task.TaskID, nodeIdx, s.nodes[nodeIdx].NodeID, eft, octValue, metric)
		} else {
			// HEFT: 使用EFT (相对于baseTime的秒数)
			metric = finishTime.Sub(baseTime).Seconds()
			metricName = "EFT"

			log.Printf("[DEBUG] 节点 %d (%s): 开始=%s, 结束=%s, EFT=%.4f",
				nodeIdx, s.nodes[nodeIdx].NodeID,
				startTime.Format("15:04:05.000"),
				finishTime.Format("15:04:05.000"), metric)
		}

		// 选择指标最小的节点
		if bestNode == -1 || metric < minMetric {
			log.Printf("[DEBUG] 更新最佳选择: 节点 %d -> %d, %s %.4f -> %.4f",
				bestNode, nodeIdx, metricName, minMetric, metric)
			bestNode = nodeIdx
			minMetric = metric
			minFinishTime = finishTime
			bestStartTime = startTime
		}
	}

	// 检查是否找到了合适的节点
	if bestNode == -1 {
		log.Printf("[ERROR] 任务 %d 无法找到满足资源约束的节点！CPU需求=%d, 内存需求=%d, GPU需求=%d",
			task.TaskID, task.CPURequirement, task.MemoryRequirement, task.GPURequirement)

		// 不使用强制分配，而是寻找最佳可用节点（忽略资源约束）
		log.Printf("[WARNING] 为任务 %d 寻找最佳可用节点（忽略资源约束）", task.TaskID)

		minMetric = math.Inf(1)
		for nodeIdx := range s.nodes {
			startTime, finishTime := s.calculateTaskTimeOnNode(task, nodeIdx, nodeSchedules[nodeIdx], taskScheduleMap, baseTime)

			// 计算相应的指标
			var metric float64
			if strings.ToUpper(s.algorithm) == "PPCFT" {
				eft := finishTime.Sub(baseTime).Seconds()
				ccmValue := 0.0
				if len(task.CCM) > nodeIdx {
					ccmValue = task.CCM[nodeIdx]
				}
				metric = eft + ccmValue
			} else {
				metric = finishTime.Sub(baseTime).Seconds()
			}

			if bestNode == -1 || metric < minMetric {
				bestNode = nodeIdx
				bestStartTime = startTime
				minFinishTime = finishTime
				minMetric = metric
			}
		}

		if bestNode == -1 {
			// 如果仍然找不到节点，使用第一个节点
			bestNode = 0
			bestStartTime = baseTime
			minFinishTime = baseTime.Add(time.Hour) // 设置1小时而不是24小时
		}
	}

	log.Printf("[DEBUG] 任务 %d 最终选择: 节点 %d (%s), 开始=%s, 结束=%s",
		task.TaskID, bestNode, s.nodes[bestNode].NodeID,
		bestStartTime.Format("15:04:05.000"),
		minFinishTime.Format("15:04:05.000"))

	return bestNode, bestStartTime, minFinishTime
}

// checkResourceConstraints 检查节点是否满足任务的资源约束
func (s *DAGScheduler) checkResourceConstraints(task DAGTask, node NodePerformanceProfile) bool {
	// 检查GPU资源约束
	if task.GPURequirement > 0 && node.GPUCapacity < task.GPURequirement {
		log.Printf("[DEBUG] GPU约束检查失败: 任务%d需要%d GPU, 节点%s只有%d GPU",
			task.TaskID, task.GPURequirement, node.NodeID, node.GPUCapacity)
		return false
	}

	// 检查CPU资源约束
	if task.CPURequirement > 0 && node.CPUCapacity < task.CPURequirement {
		log.Printf("[DEBUG] CPU约束检查失败: 任务%d需要%d mCPU, 节点%s只有%d mCPU",
			task.TaskID, task.CPURequirement, node.NodeID, node.CPUCapacity)
		return false
	}

	// 检查内存资源约束
	if task.MemoryRequirement > 0 && node.MemoryCapacity < task.MemoryRequirement {
		log.Printf("[DEBUG] 内存约束检查失败: 任务%d需要%d MB, 节点%s只有%d MB",
			task.TaskID, task.MemoryRequirement, node.NodeID, node.MemoryCapacity)
		return false
	}

	log.Printf("[DEBUG] 资源约束检查通过: 任务%d可以在节点%s上运行",
		task.TaskID, node.NodeID)
	return true
}

// 资源使用情况跟踪结构
type ResourceUsage struct {
	CPUUsed    int // 已使用的CPU (mCPU)
	MemoryUsed int // 已使用的内存 (MB)
	GPUUsed    int // 已使用的GPU
}

// checkResourceAvailabilityAtTime 检查在指定时间段内节点是否有足够资源
func (s *DAGScheduler) checkResourceAvailabilityAtTime(task DAGTask, nodeIdx int,
	startTime time.Time, endTime time.Time, nodeSchedule []DAGTaskSchedule) bool {

	node := s.nodes[nodeIdx]

	// 计算在指定时间段内的资源使用情况
	resourceUsage := ResourceUsage{}

	for _, scheduled := range nodeSchedule {
		// 检查是否与指定时间段有重叠 (使用左闭右开区间 [start, end))
		// 任务在EndTime时刻释放资源，所以EndTime不包含在占用时间内
		if scheduled.StartTime.Before(endTime) && scheduled.EndTime.After(startTime) {
			resourceUsage.CPUUsed += int(scheduled.CPUUsage)
			resourceUsage.MemoryUsed += int(scheduled.MemoryUsage)
			resourceUsage.GPUUsed += int(scheduled.GPUUsage)
		}
	}

	// 检查加上新任务后是否超过节点容量
	totalCPU := resourceUsage.CPUUsed + int(task.CPURequirement)
	totalMemory := resourceUsage.MemoryUsed + int(task.MemoryRequirement)
	totalGPU := resourceUsage.GPUUsed + int(task.GPURequirement)

	log.Printf("[DEBUG] 节点 %d 资源检查: 时间段[%s-%s], CPU(%d+%d=%d/%d), 内存(%d+%d=%d/%d), GPU(%d+%d=%d/%d)",
		nodeIdx, startTime.Format("15:04:05"), endTime.Format("15:04:05"),
		resourceUsage.CPUUsed, int(task.CPURequirement), totalCPU, node.CPUCapacity,
		resourceUsage.MemoryUsed, int(task.MemoryRequirement), totalMemory, node.MemoryCapacity,
		resourceUsage.GPUUsed, int(task.GPURequirement), totalGPU, node.GPUCapacity)

	if int64(totalCPU) > node.CPUCapacity {
		log.Printf("[DEBUG] CPU资源不足: 需要%d, 可用%d", totalCPU, node.CPUCapacity)
		return false
	}

	if int64(totalMemory) > node.MemoryCapacity {
		log.Printf("[DEBUG] 内存资源不足: 需要%d, 可用%d", totalMemory, node.MemoryCapacity)
		return false
	}

	if int64(totalGPU) > node.GPUCapacity {
		log.Printf("[DEBUG] GPU资源不足: 需要%d, 可用%d", totalGPU, node.GPUCapacity)
		return false
	}

	return true
}

// calculateTaskTimeOnNode 计算任务在指定节点上的执行时间
func (s *DAGScheduler) calculateTaskTimeOnNode(task DAGTask, nodeIdx int,
	nodeSchedule []DAGTaskSchedule, taskScheduleMap map[int]*DAGTaskSchedule, baseTime time.Time) (time.Time, time.Time) {

	node := s.nodes[nodeIdx]

	// 算法特定的调试日志
	log.Printf("[%s] calculateTaskTimeOnNode: 任务%d在节点%d, 算法=%s",
		strings.ToUpper(s.algorithm), task.TaskID, nodeIdx, s.algorithm)

	// 计算执行时间
	executionDuration := time.Duration(task.ComputationCost / node.ComputePower * float64(time.Second))
	log.Printf("[DEBUG] 任务 %d 在节点 %d: 计算量=%.1f, 计算能力=%.1fx, 执行时间=%v",
		task.TaskID, nodeIdx, task.ComputationCost, node.ComputePower, executionDuration)

	// 计算最早开始时间（考虑依赖关系）
	earliestStart := baseTime
	log.Printf("[DEBUG] 任务 %d 基准开始时间: %s", task.TaskID, baseTime.Format("15:04:05.000"))

	for _, depID := range task.Dependencies {
		if depSchedule, exists := taskScheduleMap[depID]; exists {
			// 计算通信时间
			commTime := time.Duration(0)
			if commData, hasComm := task.CommunicationData[depID]; hasComm {
				commTime = s.calculateCommunicationTime(commData, depSchedule.NodeName, node.NodeID)
				log.Printf("[DEBUG] 依赖任务 %d->%d: 数据量=%.1fMB, 从%s到%s, 通信时间=%v",
					depID, task.TaskID, commData, depSchedule.NodeName, node.NodeID, commTime)
			}

			depFinishTime := depSchedule.EndTime.Add(commTime)
			log.Printf("[DEBUG] 依赖任务 %d: 完成时间=%s, 加通信时间=%s",
				depID, depSchedule.EndTime.Format("15:04:05.000"), depFinishTime.Format("15:04:05.000"))

			if depFinishTime.After(earliestStart) {
				log.Printf("[DEBUG] 更新最早开始时间: %s -> %s",
					earliestStart.Format("15:04:05.000"), depFinishTime.Format("15:04:05.000"))
				earliestStart = depFinishTime
			}
		}
	}

	// 找到节点上满足资源约束的可用时间槽
	actualStartTime := s.findAvailableTimeSlotWithResources(task, nodeIdx, earliestStart, executionDuration, nodeSchedule)
	actualFinishTime := actualStartTime.Add(executionDuration)

	if !actualStartTime.Equal(earliestStart) {
		log.Printf("[DEBUG] 节点 %d 资源冲突: 期望开始=%s, 实际开始=%s",
			nodeIdx, earliestStart.Format("15:04:05.000"), actualStartTime.Format("15:04:05.000"))
	}

	return actualStartTime, actualFinishTime
}

// findAvailableTimeSlotWithResources 在节点调度表中找到满足资源约束的可用时间槽
func (s *DAGScheduler) findAvailableTimeSlotWithResources(task DAGTask, nodeIdx int,
	earliestStart time.Time, duration time.Duration, nodeSchedule []DAGTaskSchedule) time.Time {

	// 如果节点上没有任何调度，直接返回最早开始时间
	if len(nodeSchedule) == 0 {
		return earliestStart
	}

	// 收集所有关键时间点（任务结束时间）并排序
	var keyTimePoints []time.Time
	keyTimePoints = append(keyTimePoints, earliestStart)

	for _, scheduled := range nodeSchedule {
		keyTimePoints = append(keyTimePoints, scheduled.EndTime)
	}

	// 排序时间点
	for i := 0; i < len(keyTimePoints)-1; i++ {
		for j := i + 1; j < len(keyTimePoints); j++ {
			if keyTimePoints[i].After(keyTimePoints[j]) {
				keyTimePoints[i], keyTimePoints[j] = keyTimePoints[j], keyTimePoints[i]
			}
		}
	}

	// 在每个关键时间点检查是否可以调度任务
	for _, candidateStart := range keyTimePoints {
		// 确保不早于最早开始时间
		if candidateStart.Before(earliestStart) {
			candidateStart = earliestStart
		}

		proposedEnd := candidateStart.Add(duration)

		// 检查在这个时间段内是否有足够的资源
		if s.checkResourceAvailabilityAtTime(task, nodeIdx, candidateStart, proposedEnd, nodeSchedule) {
			log.Printf("[DEBUG] 找到可用时间槽: 任务%d在节点%d, 时间[%s-%s]",
				task.TaskID, nodeIdx, candidateStart.Format("15:04:05.000"), proposedEnd.Format("15:04:05.000"))
			return candidateStart
		}
	}

	// 如果在所有关键时间点都无法调度，尝试在最后一个任务结束后调度
	if len(nodeSchedule) > 0 {
		latestEndTime := nodeSchedule[0].EndTime
		for _, scheduled := range nodeSchedule {
			if scheduled.EndTime.After(latestEndTime) {
				latestEndTime = scheduled.EndTime
			}
		}

		finalStart := latestEndTime
		if finalStart.Before(earliestStart) {
			finalStart = earliestStart
		}

		log.Printf("[DEBUG] 在所有任务结束后调度: 任务%d在节点%d, 时间[%s-%s]",
			task.TaskID, nodeIdx, finalStart.Format("15:04:05.000"), finalStart.Add(duration).Format("15:04:05.000"))
		return finalStart
	}

	// 最后的备选方案
	log.Printf("[WARNING] 无法为任务%d在节点%d找到合适的资源时间槽，使用最早开始时间", task.TaskID, nodeIdx)
	return earliestStart
}

// findAvailableTimeSlot 保留原有的时间槽查找逻辑作为备用
func (s *DAGScheduler) findAvailableTimeSlot(earliestStart time.Time, duration time.Duration,
	nodeSchedule []DAGTaskSchedule) time.Time {

	if len(nodeSchedule) == 0 {
		return earliestStart
	}

	// 检查是否可以在最早开始时间开始
	proposedEnd := earliestStart.Add(duration)

	for _, scheduled := range nodeSchedule {
		// 检查时间冲突 (使用左闭右开区间)
		if earliestStart.Before(scheduled.EndTime) && proposedEnd.After(scheduled.StartTime) {
			// 有冲突，尝试在这个任务结束后开始
			earliestStart = scheduled.EndTime
			proposedEnd = earliestStart.Add(duration)
		}
	}

	return earliestStart
}

// calculateTaskTimes 计算任务的通信时间和等待时间
func (s *DAGScheduler) calculateTaskTimes(task DAGTask, taskScheduleMap map[int]*DAGTaskSchedule,
	startTime time.Time) (time.Duration, time.Duration) {

	communicationTime := time.Duration(0)
	waitTime := time.Duration(0)

	// 计算通信时间
	for _, depID := range task.Dependencies {
		if depSchedule, exists := taskScheduleMap[depID]; exists {
			if commData, hasComm := task.CommunicationData[depID]; hasComm {
				commDuration := time.Duration(commData / 100.0 * float64(time.Second)) // 假设100MB/s带宽
				communicationTime += commDuration
			}

			// 计算等待时间
			depFinishTime := depSchedule.EndTime
			if startTime.After(depFinishTime) {
				waitTime += startTime.Sub(depFinishTime)
			}
		}
	}

	return communicationTime, waitTime
}

// calculateMakespan 计算总完成时间
func (s *DAGScheduler) calculateMakespan(scheduleResult []DAGTaskSchedule) time.Duration {
	if len(scheduleResult) == 0 {
		return 0
	}

	latestEnd := scheduleResult[0].EndTime
	for _, schedule := range scheduleResult {
		if schedule.EndTime.After(latestEnd) {
			latestEnd = schedule.EndTime
		}
	}

	earliestStart := scheduleResult[0].StartTime
	for _, schedule := range scheduleResult {
		if schedule.StartTime.Before(earliestStart) {
			earliestStart = schedule.StartTime
		}
	}

	return latestEnd.Sub(earliestStart)
}

// findCriticalPath 找到关键路径
func (s *DAGScheduler) findCriticalPath(tasks []DAGTask, scheduleResult []DAGTaskSchedule) []int {
	// 简化版本：找到最长的执行路径
	scheduleMap := make(map[int]*DAGTaskSchedule)
	for i := range scheduleResult {
		scheduleMap[scheduleResult[i].TaskID] = &scheduleResult[i]
	}

	// 找到出口任务（没有后继的任务）
	exitTasks := []int{}
	taskMap := make(map[int]*DAGTask)
	for i := range tasks {
		taskMap[tasks[i].TaskID] = &tasks[i]
	}

	for _, task := range tasks {
		successors := s.findSuccessors(task.TaskID, taskMap)
		if len(successors) == 0 {
			exitTasks = append(exitTasks, task.TaskID)
		}
	}

	// 从出口任务回溯找到最长路径
	longestPath := []int{}
	maxLength := 0.0

	for _, exitTask := range exitTasks {
		path, length := s.findLongestPath(exitTask, taskMap, scheduleMap)
		if length > maxLength {
			maxLength = length
			longestPath = path
		}
	}

	return longestPath
}

// findLongestPath 找到从指定任务开始的最长路径
func (s *DAGScheduler) findLongestPath(taskID int, taskMap map[int]*DAGTask,
	scheduleMap map[int]*DAGTaskSchedule) ([]int, float64) {

	task := taskMap[taskID]
	schedule := scheduleMap[taskID]

	// 检查schedule是否存在，避免空指针解引用
	if schedule == nil {
		log.Printf("[ERROR] findLongestPath: 任务 %d 在scheduleMap中不存在", taskID)
		return []int{taskID}, 0.0
	}

	if len(task.Dependencies) == 0 {
		return []int{taskID}, schedule.Duration.Seconds()
	}

	longestPath := []int{}
	maxLength := 0.0

	for _, depID := range task.Dependencies {
		path, length := s.findLongestPath(depID, taskMap, scheduleMap)
		if length > maxLength {
			maxLength = length
			longestPath = path
		}
	}

	longestPath = append(longestPath, taskID)
	totalLength := maxLength + schedule.Duration.Seconds()

	return longestPath, totalLength
}

// calculateAverageUtilization 计算平均资源利用率
func (s *DAGScheduler) calculateAverageUtilization(scheduleResult []DAGTaskSchedule) float64 {
	if len(scheduleResult) == 0 || len(s.nodes) == 0 {
		return 0.0
	}

	// 计算每个节点的利用率
	totalUtilization := 0.0

	for nodeIdx := range s.nodes {
		nodeUtilization := s.calculateNodeUtilization(nodeIdx, scheduleResult)
		totalUtilization += nodeUtilization
	}

	return totalUtilization / float64(len(s.nodes))
}

// calculateNodeUtilization 计算节点利用率
func (s *DAGScheduler) calculateNodeUtilization(nodeIdx int, scheduleResult []DAGTaskSchedule) float64 {
	nodeName := s.nodes[nodeIdx].NodeID

	// 找到在该节点上执行的任务
	nodeTasks := []DAGTaskSchedule{}
	for _, schedule := range scheduleResult {
		if schedule.NodeName == nodeName {
			nodeTasks = append(nodeTasks, schedule)
		}
	}

	if len(nodeTasks) == 0 {
		return 0.0
	}

	// 计算总执行时间
	totalExecTime := time.Duration(0)
	for _, task := range nodeTasks {
		totalExecTime += task.Duration
	}

	// 计算总时间跨度
	earliestStart := nodeTasks[0].StartTime
	latestEnd := nodeTasks[0].EndTime

	for _, task := range nodeTasks {
		if task.StartTime.Before(earliestStart) {
			earliestStart = task.StartTime
		}
		if task.EndTime.After(latestEnd) {
			latestEnd = task.EndTime
		}
	}

	totalSpan := latestEnd.Sub(earliestStart)
	if totalSpan == 0 {
		return 0.0
	}

	return float64(totalExecTime) / float64(totalSpan)
}

// scheduleWithPEFT 使用PEFT (Predict Earliest Finish Time) 算法调度DAG任务
// 复用HEFT的主体结构，但使用PEFT特有的优先级计算
func (s *DAGScheduler) scheduleWithPEFT(tasks []DAGTask) (*DAGScheduleResult, error) {
	startTime := time.Now()
	log.Printf("=== [PEFT] PEFT算法被调用！ ===")
	log.Printf("[PEFT] 开始PEFT算法调度，任务数量: %d", len(tasks))
	fmt.Printf("=== [PEFT] PEFT算法被调用！任务数量: %d ===\n", len(tasks))

	// 第一阶段：计算PEFT优先级（基于Optimistic Cost Table）
	err := s.calculatePEFTOptimisticCostTable(tasks)
	if err != nil {
		return nil, fmt.Errorf("计算PEFT优先级失败: %v", err)
	}

	// 按PEFT优先级排序任务（PEFT: 优先级越小越优先调度）
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].RankUp < sortedTasks[j].RankUp // PEFT: 小的优先级值优先
	})

	log.Printf("[PEFT] 任务优先级排序完成")
	for i, task := range sortedTasks {
		log.Printf("[PEFT] 任务 %d: 优先级 %.4f", task.TaskID, task.RankUp)
		if i >= 5 { // 只显示前5个
			break
		}
	}

	// 第二阶段：使用HEFT的调度逻辑（复用scheduleTasksToNodes）
	nodeSchedules, err := s.scheduleTasksToNodes(sortedTasks)
	if err != nil {
		return nil, fmt.Errorf("PEFT任务调度失败: %v", err)
	}

	// 展平调度结果
	var allSchedules []DAGTaskSchedule
	for _, schedules := range nodeSchedules {
		allSchedules = append(allSchedules, schedules...)
	}

	// 计算调度指标（复用HEFT的函数）
	makespan := s.calculateMakespan(allSchedules)
	criticalPath := s.findCriticalPath(tasks, allSchedules)
	avgUtilization := s.calculateAverageUtilization(allSchedules)

	log.Printf("[PEFT] 调度完成，Makespan: %v, 任务数: %d", makespan, len(allSchedules))

	result := &DAGScheduleResult{
		Tasks:              allSchedules,
		Makespan:           makespan,
		CriticalPath:       criticalPath,
		AverageUtilization: avgUtilization,
		SchedulingTime:     time.Since(startTime),
		CreatedAt:          time.Now(),
	}

	return result, nil
}

// calculatePEFTOptimisticCostTable 计算PEFT的Optimistic Cost Table（复用PPCFT的实现结构）
func (s *DAGScheduler) calculatePEFTOptimisticCostTable(tasks []DAGTask) error {
	log.Printf("[PEFT] 开始计算Optimistic Cost Table")

	// 创建任务映射（复用PPCFT的模式）
	taskMap := make(map[int]*DAGTask)
	for i := range tasks {
		taskMap[tasks[i].TaskID] = &tasks[i]
		// 初始化OptimisticCostTable
		tasks[i].OptimisticCostTable = make([]float64, len(s.nodes))
	}

	// 使用拓扑排序从出口任务开始计算（复用PPCFT的拓扑排序逻辑）
	visitedForOCT := make(map[int]bool)

	// 找到所有出口任务（没有后继的任务）
	exitTasks := []int{}
	for _, task := range tasks {
		successors := s.findSuccessors(task.TaskID, taskMap)
		if len(successors) == 0 {
			exitTasks = append(exitTasks, task.TaskID)
		}
	}

	log.Printf("[PEFT] 找到 %d 个出口任务: %v", len(exitTasks), exitTasks)

	// 从出口任务开始递归计算OCT
	for _, exitTaskID := range exitTasks {
		s.calculatePEFTOCTRecursive(taskMap[exitTaskID], taskMap, visitedForOCT)
	}

	// 确保所有任务都被访问到
	for _, task := range tasks {
		if !visitedForOCT[task.TaskID] {
			s.calculatePEFTOCTRecursive(&task, taskMap, visitedForOCT)
		}
	}

	// 计算每个任务的平均OCT作为优先级（存储在RankUp中）
	for i := range tasks {
		task := &tasks[i]
		totalCost := 0.0
		validCosts := 0
		for _, cost := range task.OptimisticCostTable {
			if !math.IsInf(cost, 1) && cost > 0 {
				totalCost += cost
				validCosts++
			}
		}
		if validCosts > 0 {
			task.RankUp = totalCost / float64(validCosts)
		} else {
			task.RankUp = 0.0
		}
		// PEFT: 设置Priority字段用于调度排序
		task.Priority = task.RankUp
		log.Printf("[PEFT] 任务 %d OCT平均值: %.4f (OCT: %v)", task.TaskID, task.RankUp, task.OptimisticCostTable)
	}

	log.Printf("[PEFT] Optimistic Cost Table计算完成")
	return nil
}

// calculatePEFTOCTRecursive 递归计算PEFT的Optimistic Cost Table（基于PPCFT的CPM计算逻辑）
func (s *DAGScheduler) calculatePEFTOCTRecursive(task *DAGTask, taskMap map[int]*DAGTask, visited map[int]bool) {
	if visited[task.TaskID] {
		return
	}

	successors := s.findSuccessors(task.TaskID, taskMap)

	// 初始化OCT矩阵
	if len(task.OptimisticCostTable) == 0 {
		task.OptimisticCostTable = make([]float64, len(s.nodes))
	}

	for nodeIdx, node := range s.nodes {
		// 计算基础执行时间，考虑资源约束（复用PPCFT的资源检查逻辑）
		var baseExecTime float64
		if s.canTaskRunOnNode(task, node) {
			baseExecTime = task.ComputationCost / node.ComputePower
		} else {
			// 如果当前任务无法在该节点运行，执行时间为无穷大
			baseExecTime = math.Inf(1)
		}

		if len(successors) == 0 {
			// 出口任务：OCT(τ_exit, n_i) = w̃_{u,i}
			task.OptimisticCostTable[nodeIdx] = baseExecTime
		} else {
			// 非出口任务：先递归计算所有后继任务的OCT
			for _, succID := range successors {
				if !visited[succID] {
					s.calculatePEFTOCTRecursive(taskMap[succID], taskMap, visited)
				}
			}

			// PEFT的OCT计算：OCT(τ_u, n_i) = w̃_{u,i} + max_{τ_v ∈ succ(τ_u)} { min_{n_j ∈ N} { OCT(τ_v, n_j) + c_{u,v}^{i,j} } }
			maxSuccessorCost := 0.0
			for _, succID := range successors {
				successor := taskMap[succID]

				// 计算 min_{n_j ∈ N} { OCT(τ_v, n_j) + c_{u,v}^{i,j} }
				minCommCost := math.Inf(1)
				for succNodeIdx := range s.nodes {
					commCost := 0.0
					if nodeIdx != succNodeIdx {
						// 使用PPCFT的通信成本计算函数（已验证正确）
						if commData, exists := successor.CommunicationData[task.TaskID]; exists {
							commCost = s.calculateCommunicationCostForPPCFT(commData, nodeIdx, succNodeIdx)
						}
					}

					totalCost := successor.OptimisticCostTable[succNodeIdx] + commCost
					if totalCost < minCommCost {
						minCommCost = totalCost
					}
				}

				if minCommCost > maxSuccessorCost {
					maxSuccessorCost = minCommCost
				}
			}

			task.OptimisticCostTable[nodeIdx] = baseExecTime + maxSuccessorCost
		}
	}

	visited[task.TaskID] = true
	log.Printf("[PEFT] 任务 %d OCT计算完成: %v", task.TaskID, task.OptimisticCostTable)
}

// =================== PPCFT (Partial Prediction Critical Path First) 算法实现 ===================

// scheduleWithPPCFT 使用PPCFT算法调度DAG任务
// 按照论文Algorithm 1的完整实现
func (s *DAGScheduler) scheduleWithPPCFT(tasks []DAGTask) (*DAGScheduleResult, error) {
	startTime := time.Now()
	log.Printf("PPCFT_ALGORITHM_EXECUTION_MARKER_STARTED: 开始PPCFT算法调度，任务数量: %d", len(tasks))
	log.Printf("[PPCFT] 节点数量: %d", len(s.nodes))
	log.Printf("[PPCFT] 算法名称: %s", s.algorithm)

	// Step 1: 计算基础执行时间 (Compute baseline execution times)
	s.computeBaselineExecutionTimes(tasks)
	log.Printf("[PPCFT] 完成基础执行时间计算")

	// Step 2: Backward pass - 计算CPM值 (Cost Prediction Matrix)
	err := s.computeCPM(tasks)
	if err != nil {
		return nil, fmt.Errorf("计算CPM失败: %v", err)
	}
	log.Printf("[PPCFT] 完成CPM计算")

	// Step 3: Forward pass - 计算HCPM值 (Historical Cost Prediction Matrix)
	err = s.computeHCPM(tasks)
	if err != nil {
		return nil, fmt.Errorf("计算HCPM失败: %v", err)
	}
	log.Printf("[PPCFT] 完成HCPM计算")

	// Step 4: 计算任务优先级 (基于CPM的调和平均数)
	s.computeHarmonicRankFromCPM(tasks)
	log.Printf("[PPCFT] 完成任务优先级计算")

	// Step 5: 按优先级排序任务
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].HarmonicRank > sortedTasks[j].HarmonicRank
	})

	// Step 6: 预分配处理器（基于CPM+HCPM最小值）
	s.predictProcessorAssignments(tasks)
	log.Printf("[PPCFT] 完成处理器预分配")

	// Step 7: 初始化CCM并进行冲突检测更新
	s.initializeCCMAndDetectConflicts(sortedTasks)
	log.Printf("[PPCFT] 完成CCM初始化和冲突检测")

	// 输出CCM结果表格
	s.printCCMTable(sortedTasks)

	// Step 8: 使用HEFT的调度逻辑，但采用EFT_CCM衡量指标
	nodeSchedules, err := s.scheduleTasksToNodes(sortedTasks)
	if err != nil {
		return nil, fmt.Errorf("PPCFT任务调度失败: %v", err)
	}

	// 展平调度结果
	var allSchedules []DAGTaskSchedule
	for _, schedules := range nodeSchedules {
		allSchedules = append(allSchedules, schedules...)
	}

	// 计算调度指标
	makespan := s.calculateMakespan(allSchedules)
	criticalPath := s.findCriticalPath(tasks, allSchedules)
	avgUtilization := s.calculateAverageUtilization(allSchedules)

	log.Printf("[PPCFT] 调度完成，Makespan: %v, 关键路径长度: %d", makespan, len(criticalPath))

	result := &DAGScheduleResult{
		Tasks:              allSchedules,
		Makespan:           makespan,
		CriticalPath:       criticalPath,
		AverageUtilization: avgUtilization,
		SchedulingTime:     time.Since(startTime),
		CreatedAt:          time.Now(),
	}

	return result, nil
}

// =================== PPCFT 核心算法实现 ===================

// computeBaselineExecutionTimes 计算基础执行时间 w̃_{u,i}
func (s *DAGScheduler) computeBaselineExecutionTimes(tasks []DAGTask) {
	for i := range tasks {
		for nodeIdx, node := range s.nodes {
			// w̃_{u,i} = computation_cost / compute_power
			if len(tasks[i].CPM) == 0 {
				tasks[i].CPM = make([]float64, len(s.nodes))
			}
			// 这里先存储基础执行时间，稍后会在CPM计算中被覆盖
			tasks[i].CPM[nodeIdx] = tasks[i].ComputationCost / node.ComputePower
		}
	}
}

// computeCPM 计算Cost Prediction Matrix (论文公式1)
// CPM(τ_u, n_i) = w̃_{u,i} + max_{τ_v ∈ succ(τ_u)} { min_{n_j ∈ N} { CPM(τ_v, n_j) + c_{u,v}^{i,j} } }
func (s *DAGScheduler) computeCPM(tasks []DAGTask) error {
	taskMap := make(map[int]*DAGTask)
	for i := range tasks {
		taskMap[tasks[i].TaskID] = &tasks[i]
		tasks[i].CPM = make([]float64, len(s.nodes))
	}

	// 使用拓扑排序的逆序（从出口任务开始）
	visitedForCPM := make(map[int]bool)

	// 先找到所有出口任务（没有后继的任务）
	exitTasks := []int{}
	for _, task := range tasks {
		successors := s.findSuccessors(task.TaskID, taskMap)
		if len(successors) == 0 {
			exitTasks = append(exitTasks, task.TaskID)
		}
	}

	log.Printf("[PPCFT] 找到 %d 个出口任务: %v", len(exitTasks), exitTasks)

	// 从出口任务开始递归计算CPM
	for _, exitTaskID := range exitTasks {
		s.computeCPMRecursive(taskMap[exitTaskID], taskMap, visitedForCPM)
	}

	// 确保所有任务都被访问到
	for _, task := range tasks {
		if !visitedForCPM[task.TaskID] {
			s.computeCPMRecursive(&task, taskMap, visitedForCPM)
		}
	}

	log.Printf("[PPCFT] CPM计算完成")

	// 输出CPM结果表格
	s.printCPMTable(tasks)

	return nil
}

// computeCPMRecursive 递归计算CPM值
func (s *DAGScheduler) computeCPMRecursive(task *DAGTask, taskMap map[int]*DAGTask, visited map[int]bool) {
	if visited[task.TaskID] {
		return
	}

	successors := s.findSuccessors(task.TaskID, taskMap)

	// 初始化CPM矩阵
	if len(task.CPM) == 0 {
		task.CPM = make([]float64, len(s.nodes))
	}

	for nodeIdx, node := range s.nodes {
		// 计算基础执行时间，如果任务无法在该节点运行则为无穷大
		var baseExecTime float64
		if s.canTaskRunOnNode(task, node) {
			baseExecTime = task.ComputationCost / node.ComputePower
		} else {
			// 如果当前任务无法在该节点运行，执行时间为无穷大
			baseExecTime = math.Inf(1)
		}

		if len(successors) == 0 {
			// 出口任务：CPM(τ_exit) = w̃_{u,i}
			task.CPM[nodeIdx] = baseExecTime
		} else {
			// 非出口任务：先递归计算所有后继任务的CPM
			for _, succID := range successors {
				if !visited[succID] {
					s.computeCPMRecursive(taskMap[succID], taskMap, visited)
				}
			}

			// 计算 max_{τ_v ∈ succ(τ_u)} { min_{n_j ∈ N} { CPM(τ_v, n_j) + c_{u,v}^{i,j} } }
			maxSuccessorCost := 0.0
			for _, succID := range successors {
				successor := taskMap[succID]

				// 计算 min_{n_j ∈ N} { CPM(τ_v, n_j) + c_{u,v}^{i,j} }
				minCommCost := math.Inf(1)
				for succNodeIdx := range s.nodes {
					commCost := 0.0
					if nodeIdx != succNodeIdx {
						// 修正：通信数据存储在接收方（后继任务）的CommunicationData中
						// 查找后继任务的CommunicationData[当前任务ID]
						if commData, exists := successor.CommunicationData[task.TaskID]; exists {
							// 添加调试日志：函数调用前
							if task.TaskID == 8 && nodeIdx == 1 {
								log.Printf("[DEBUG] 准备调用calculateCommunicationCostForPPCFT: 任务8在节点1→节点%d, 数据量=%.1f", succNodeIdx, commData)
							}
							commCost = s.calculateCommunicationCostForPPCFT(commData, nodeIdx, succNodeIdx)
							// 调试日志：输出通信成本计算
							if task.TaskID == 8 && nodeIdx == 1 {
								log.Printf("[DEBUG] 任务8在节点1→节点%d: 数据量=%.1f, 通信成本=%.6f", succNodeIdx, commData, commCost)
							}
						} else {
							// 添加调试日志：没有通信数据
							if task.TaskID == 8 && nodeIdx == 1 {
								log.Printf("[DEBUG] 任务8在节点1→节点%d: 没有找到通信数据 (在后继任务%d的CommunicationData[%d]中)", succNodeIdx, succID, task.TaskID)
							}
						}
					} else {
						// 添加调试日志：同节点情况
						if task.TaskID == 8 && nodeIdx == 1 {
							log.Printf("[DEBUG] 任务8在节点1→节点%d: 同节点，通信成本=0", succNodeIdx)
						}
					}

					totalCost := successor.CPM[succNodeIdx] + commCost
					if totalCost < minCommCost {
						minCommCost = totalCost
					}
					// 调试日志：输出每个选择的成本
					if task.TaskID == 8 && nodeIdx == 1 {
						log.Printf("[DEBUG] 任务8在节点1→节点%d: CPM[9][%d]=%.4f + 通信成本=%.6f = 总成本%.6f", succNodeIdx, succNodeIdx, successor.CPM[succNodeIdx], commCost, totalCost)
					}
				}

				if minCommCost > maxSuccessorCost {
					maxSuccessorCost = minCommCost
				}
			}

			task.CPM[nodeIdx] = baseExecTime + maxSuccessorCost
		}
	}

	visited[task.TaskID] = true
	log.Printf("[PPCFT] 任务 %d CPM计算完成: %v", task.TaskID, task.CPM)
}

// canTaskRunOnNode 检查任务是否可以在指定节点上运行（资源约束检查）
func (s *DAGScheduler) canTaskRunOnNode(task *DAGTask, node NodePerformanceProfile) bool {
	// 检查CPU需求
	if task.CPURequirement > node.CPUCapacity {
		return false
	}

	// 检查内存需求
	if task.MemoryRequirement > node.MemoryCapacity {
		return false
	}

	// 检查GPU需求
	if task.GPURequirement > node.GPUCapacity {
		return false
	}

	return true
}

// getActualNetworkBandwidth 获取实际节点间网络带宽
func (s *DAGScheduler) getActualNetworkBandwidth(nodeA, nodeB int) float64 {
	if nodeA == nodeB {
		return math.Inf(1) // 同一节点内无通信延迟
	}

	// 使用目标节点的网络带宽配置（与HEFT算法保持一致）
	if nodeB < len(s.nodes) && s.nodes[nodeB].NetworkBandwidth > 0 {
		return s.nodes[nodeB].NetworkBandwidth
	}

	return 100.0 // 默认带宽100MB/s
}

// calculateCommunicationCostForPPCFT 计算PPCFT算法中的通信成本（包含网络延迟）
func (s *DAGScheduler) calculateCommunicationCostForPPCFT(dataSize float64, fromNodeIdx, toNodeIdx int) float64 {
	if fromNodeIdx == toNodeIdx {
		//log.Printf("[DEBUG] 同节点的通信成本为0")
		return 0.0 // 同一节点内无通信成本
	}

	// 获取带宽
	bandwidth := s.getActualNetworkBandwidth(fromNodeIdx, toNodeIdx)
	if math.IsInf(bandwidth, 1) {
		//log.Printf("[DEBUG] 节点%d到节点%d的带宽为无穷大", fromNodeIdx, toNodeIdx)
		return 0.0
	}

	// 计算数据传输时间
	transferTime := dataSize / bandwidth // 秒

	// 计算网络延迟（如果有网络矩阵）
	latencyTime := 0.0
	if len(s.nodes) > 0 && len(s.nodes[0].NetworkMatrix) > 0 &&
		fromNodeIdx < len(s.nodes) && fromNodeIdx < len(s.nodes[0].NetworkMatrix) &&
		toNodeIdx < len(s.nodes[0].NetworkMatrix[fromNodeIdx]) {
		networkLatency := s.nodes[fromNodeIdx].NetworkMatrix[fromNodeIdx][toNodeIdx] // 毫秒
		latencyTime = networkLatency / 1000.0                                        // 毫秒转秒
	}

	// 总通信成本 = 数据传输时间 + 网络延迟
	totalCost := transferTime + latencyTime

	// 调试日志：输出通信成本计算详情
	//log.Printf("[DEBUG] calculateCommunicationCostForPPCFT: 数据量=%.1f, 从节点%d到节点%d, 带宽=%.1f, 传输时间=%.6f, 延迟=%.6f, 总成本=%.6f",
	//dataSize, fromNodeIdx, toNodeIdx, bandwidth, transferTime, latencyTime, totalCost)

	return totalCost
}

// computeHCPM 计算Historical Cost Prediction Matrix (论文公式2)
// HCPM(τ_u, n_i) = max_{τ_v ∈ pred(τ_u)} { min_{n_j ∈ N} [ HCPM(τ_v, n_j) + c_{v,u}^{j,i} + w̃_{v,j} ] }
func (s *DAGScheduler) computeHCPM(tasks []DAGTask) error {
	taskMap := make(map[int]*DAGTask)
	for i := range tasks {
		taskMap[tasks[i].TaskID] = &tasks[i]
		tasks[i].HCPM = make([]float64, len(s.nodes))
	}

	// 找到所有入口任务（没有前驱的任务）
	entryTasks := []int{}
	for _, task := range tasks {
		predecessors := s.findPredecessors(task.TaskID, taskMap)
		if len(predecessors) == 0 {
			entryTasks = append(entryTasks, task.TaskID)
		}
	}

	log.Printf("[PPCFT] 找到 %d 个入口任务: %v", len(entryTasks), entryTasks)

	// 使用拓扑排序（从入口任务开始）
	visitedForHCPM := make(map[int]bool)

	// 从入口任务开始递归计算HCPM
	for _, entryTaskID := range entryTasks {
		s.computeHCPMRecursive(taskMap[entryTaskID], taskMap, visitedForHCPM)
	}

	// 确保所有任务都被访问到
	for _, task := range tasks {
		if !visitedForHCPM[task.TaskID] {
			s.computeHCPMRecursive(&task, taskMap, visitedForHCPM)
		}
	}

	log.Printf("[PPCFT] HCPM计算完成")

	// 输出HCPM结果表格
	s.printHCPMTable(tasks)

	return nil
}

// computeHCPMRecursive 递归计算HCPM值
func (s *DAGScheduler) computeHCPMRecursive(task *DAGTask, taskMap map[int]*DAGTask, visited map[int]bool) {
	if visited[task.TaskID] {
		return
	}

	predecessors := s.findPredecessors(task.TaskID, taskMap)

	// 初始化HCPM矩阵
	if len(task.HCPM) == 0 {
		task.HCPM = make([]float64, len(s.nodes))
	}

	for nodeIdx, _ := range s.nodes {
		// 注意：HCPM公式中不包含当前任务的执行时间，只计算到数据传输到目标节点为止
		// 因此不需要检查当前任务是否可以在该节点上运行

		if len(predecessors) == 0 {
			// 入口任务：HCPM(τ_entry, n_i) = 0
			task.HCPM[nodeIdx] = 0
		} else {
			// 非入口任务：先递归计算所有前驱任务的HCPM
			for _, predID := range predecessors {
				if !visited[predID] {
					s.computeHCPMRecursive(taskMap[predID], taskMap, visited)
				}
			}

			// 计算 max_{τ_v ∈ proc(τ_u)} { min_{n_j ∈ N} [ HCPM(τ_v, n_j) + c_{v,u}^{j,i} + w̃_{v,j} ] }
			maxPredecessorCost := 0.0
			for _, predID := range predecessors {
				predecessor := taskMap[predID]

				// 计算 min_{n_j ∈ N} [ HCPM(τ_v, n_j) + c_{v,u}^{j,i} + w̃_{v,j} ]
				minCommCost := math.Inf(1)
				for predNodeIdx, predNode := range s.nodes {
					commCost := 0.0
					if predNodeIdx != nodeIdx {
						// 计算通信成本：从前驱节点到当前节点（包含网络延迟）
						// 修正：通信数据存储在接收方（当前任务）的CommunicationData中
						// 查找当前任务的CommunicationData[前驱任务ID]
						if commData, exists := task.CommunicationData[predID]; exists {
							commCost = s.calculateCommunicationCostForPPCFT(commData, predNodeIdx, nodeIdx)
						}
					}

					// 计算前驱任务在该节点的执行时间
					var predExecTime float64
					if s.canTaskRunOnNode(predecessor, predNode) {
						predExecTime = predecessor.ComputationCost / predNode.ComputePower
					} else {
						// 如果前驱任务无法在该节点运行，执行时间为无穷大
						predExecTime = math.Inf(1)
					}
					totalCost := predecessor.HCPM[predNodeIdx] + commCost + predExecTime
					if totalCost < minCommCost {
						minCommCost = totalCost
					}
				}

				if minCommCost > maxPredecessorCost {
					maxPredecessorCost = minCommCost
				}
			}

			task.HCPM[nodeIdx] = maxPredecessorCost
		}
	}

	visited[task.TaskID] = true
	log.Printf("[PPCFT] 任务 %d HCPM计算完成: %v", task.TaskID, task.HCPM)
}

// findPredecessors 找到任务的前驱任务
func (s *DAGScheduler) findPredecessors(taskID int, taskMap map[int]*DAGTask) []int {
	// 前驱任务是当前任务依赖的任务
	if task, exists := taskMap[taskID]; exists {
		return task.Dependencies
	}
	return []int{}
}

// computeHarmonicRankFromCPM 计算基于CPM调和平均数的任务优先级 (论文公式5)
// rank(τ_u) = N / Σ(1/CPM(τ_u, n_t))
func (s *DAGScheduler) computeHarmonicRankFromCPM(tasks []DAGTask) {
	N := float64(len(s.nodes))

	for i := range tasks {
		task := &tasks[i]

		// 计算 Σ(1/CPM(τ_u, n_t))
		sumInverseCSPM := 0.0
		for nodeIdx := range s.nodes {
			if task.CPM[nodeIdx] > 0 {
				sumInverseCSPM += 1.0 / task.CPM[nodeIdx]
			} else {
				// 避免除零错误，使用一个很小的正数
				sumInverseCSPM += 1.0 / 0.001
			}
		}

		// 计算调和平均数 rank(τ_u) = N / Σ(1/CPM(τ_u, n_t))
		if sumInverseCSPM > 0 {
			task.HarmonicRank = N / sumInverseCSPM
		} else {
			task.HarmonicRank = 0.0
		}

		log.Printf("[PPCFT] 任务 %d 调和排序值: %.4f (CPM: %v)", task.TaskID, task.HarmonicRank, task.CPM)
		log.Printf("[PPCFT] 任务 %d 详细计算: N=%v, sumInverse=%.6f, HarmonicRank=%.6f", task.TaskID, N, sumInverseCSPM, task.HarmonicRank)
	}
}

// initializeReadyList 初始化就绪列表
func (s *DAGScheduler) initializeReadyList(tasks []DAGTask) []DAGTask {
	readyList := []DAGTask{}

	// 找到所有没有依赖的任务作为初始就绪任务
	for _, task := range tasks {
		if len(task.Dependencies) == 0 {
			readyList = append(readyList, task)
		}
	}

	// 按调和排序值降序排序
	sort.Slice(readyList, func(i, j int) bool {
		return readyList[i].HarmonicRank > readyList[j].HarmonicRank
	})

	log.Printf("[PPCFT] 初始就绪列表包含 %d 个任务", len(readyList))
	return readyList
}

// predictProcessorAssignments 预分配处理器（基于CPM+HCPM最小值）
func (s *DAGScheduler) predictProcessorAssignments(tasks []DAGTask) {
	for i := range tasks {
		task := &tasks[i]

		// 为每个任务预测最佳处理器 (基于CPM+HCPM最小值)
		bestProcessor := -1
		minCombinedCost := math.Inf(1)

		for nodeIdx := range s.nodes {
			combinedCost := task.CPM[nodeIdx] + task.HCPM[nodeIdx]
			if combinedCost < minCombinedCost {
				minCombinedCost = combinedCost
				bestProcessor = nodeIdx
			}
		}

		task.PredictedProcessor = bestProcessor
		log.Printf("[PPCFT] 任务 %d 预测处理器: %d (CPM+HCPM成本: %.4f)", task.TaskID, bestProcessor, minCombinedCost)
	}
}

// initializeCCMAndDetectConflicts 初始化CCM并进行冲突检测更新
func (s *DAGScheduler) initializeCCMAndDetectConflicts(sortedTasks []DAGTask) {
	// 1. 初始化CCM矩阵为CPM值
	for i := range sortedTasks {
		task := &sortedTasks[i]
		task.CCM = make([]float64, len(s.nodes))
		copy(task.CCM, task.CPM)
	}

	// 2. 按优先级顺序检测冲突并更新CCM（论文公式3-4）
	for i, currentTask := range sortedTasks {
		for j := 0; j < i; j++ { // 只检查优先级更高的任务
			higherPriorityTask := &sortedTasks[j]

			// 检查是否预测分配到同一处理器
			if currentTask.PredictedProcessor == higherPriorityTask.PredictedProcessor {
				processorIdx := currentTask.PredictedProcessor

				// 检查冲突条件（论文公式3）
				if s.checkPPCFTConflictCondition(*higherPriorityTask, currentTask, processorIdx) {
					// 更新CCM值（论文公式4）
					s.updatePPCFTCCMValue(higherPriorityTask, currentTask, processorIdx)
					log.Printf("[PPCFT] 检测到冲突: 任务 %d 和任务 %d 在处理器 %d",
						higherPriorityTask.TaskID, currentTask.TaskID, processorIdx)
				}
			}
		}
	}
}

// selectHighestPriorityTask 选择优先级最高的任务
func (s *DAGScheduler) selectHighestPriorityTask(readyList []DAGTask) int {
	if len(readyList) == 0 {
		return -1
	}

	// 已经按调和排序值降序排序，选择第一个
	maxPriority := readyList[0].HarmonicRank
	bestIndex := 0

	// 如果有相同优先级，选择TaskID最小的
	for i, task := range readyList {
		if task.HarmonicRank > maxPriority ||
			(task.HarmonicRank == maxPriority && task.TaskID < readyList[bestIndex].TaskID) {
			maxPriority = task.HarmonicRank
			bestIndex = i
		}
	}

	return bestIndex
}

// updateReadyList 更新就绪列表
func (s *DAGScheduler) updateReadyList(readyList []DAGTask, completedTaskIndex int, allTasks []DAGTask, scheduledTasks map[int]bool) []DAGTask {
	// 移除已调度的任务
	newReadyList := append(readyList[:completedTaskIndex], readyList[completedTaskIndex+1:]...)

	// 检查是否有新任务变为就绪状态
	for _, task := range allTasks {
		if scheduledTasks[task.TaskID] {
			continue // 已调度的任务跳过
		}

		// 检查任务是否已在就绪列表中
		inReadyList := false
		for _, readyTask := range newReadyList {
			if readyTask.TaskID == task.TaskID {
				inReadyList = true
				break
			}
		}

		if !inReadyList {
			// 检查所有依赖是否都已调度
			allDepsScheduled := true
			for _, depID := range task.Dependencies {
				if !scheduledTasks[depID] {
					allDepsScheduled = false
					break
				}
			}

			if allDepsScheduled {
				newReadyList = append(newReadyList, task)
				log.Printf("[PPCFT] 任务 %d 变为就绪状态", task.TaskID)
			}
		}
	}

	// 重新排序就绪列表
	sort.Slice(newReadyList, func(i, j int) bool {
		return newReadyList[i].HarmonicRank > newReadyList[j].HarmonicRank
	})

	return newReadyList
}

// findBestNodeWithCCM 使用CCM找到最佳节点 (论文公式6)
// EFT_CCM(τ_u, n_i) = EFT(τ_u, n_i) + CCM(τ_u, n_i)
func (s *DAGScheduler) findBestNodeWithCCM(task DAGTask, nodeSchedules [][]DAGTaskSchedule, taskScheduleMap map[int]*DAGTaskSchedule) (int, float64, float64) {
	bestNode := -1
	bestStartTime := 0.0
	bestEndTime := math.Inf(1)

	for nodeIdx, node := range s.nodes {
		// 检查资源约束
		if !s.checkResourceConstraints(task, node) {
			continue
		}

		// 计算数据就绪时间
		dataReadyTime := s.calculateDataReadyTimeForCCM(task, nodeSchedules, taskScheduleMap, nodeIdx)

		// 计算执行时间
		execTime := task.ComputationCost / node.ComputePower

		// 找到可用时间槽
		var nodeSchedule []DAGTaskSchedule
		if nodeIdx < len(nodeSchedules) {
			nodeSchedule = nodeSchedules[nodeIdx]
		}
		startTime, endTime := s.findAvailableTimeSlotForPPCFT(
			dataReadyTime, execTime, nodeSchedule)

		// 计算EFT_CCM = EFT + CCM
		ccmValue := 0.0
		if len(task.CCM) > nodeIdx {
			ccmValue = task.CCM[nodeIdx]
		}
		eftCCM := endTime + ccmValue

		log.Printf("[PPCFT] 任务 %d 在节点 %d: EFT=%.2f, CCM=%.2f, EFT_CCM=%.2f",
			task.TaskID, nodeIdx, endTime, ccmValue, eftCCM)

		if eftCCM < bestEndTime {
			bestNode = nodeIdx
			bestStartTime = startTime
			bestEndTime = endTime // 注意：这里返回的是实际的EFT，不是EFT_CCM
		}
	}

	return bestNode, bestStartTime, bestEndTime
}

// findBestNodeIgnoringConstraints 忽略资源约束找到最佳节点（PPCFT fallback）
func (s *DAGScheduler) findBestNodeIgnoringConstraints(task DAGTask, nodeSchedules [][]DAGTaskSchedule, taskScheduleMap map[int]*DAGTaskSchedule) (int, float64, float64) {
	bestNode := -1
	bestStartTime := 0.0
	bestEndTime := math.Inf(1)

	for nodeIdx := range s.nodes {
		// 计算数据就绪时间
		dataReadyTime := 0.0
		for _, depID := range task.Dependencies {
			if schedule, exists := taskScheduleMap[depID]; exists {
				scheduleEndTime := float64(schedule.EndTime.Sub(time.Time{}).Nanoseconds()) / 1e9

				// 获取通信数据量
				dataSize := 0.0
				if commData, hasComm := task.CommunicationData[depID]; hasComm {
					dataSize = commData
				}

				commTime := s.calculateCommunicationTime(dataSize, schedule.NodeID, fmt.Sprintf("node-%d", nodeIdx))
				commTimeSeconds := commTime.Seconds()
				depReadyTime := scheduleEndTime + commTimeSeconds
				if depReadyTime > dataReadyTime {
					dataReadyTime = depReadyTime
				}
			}
		}

		// 计算任务在该节点上的执行时间
		node := s.nodes[nodeIdx]
		executionTime := task.ComputationCost / node.ComputePower

		// 找到节点上的最早可用时间
		nodeReadyTime := 0.0
		if len(nodeSchedules[nodeIdx]) > 0 {
			lastTask := nodeSchedules[nodeIdx][len(nodeSchedules[nodeIdx])-1]
			nodeReadyTime = float64(lastTask.EndTime.Sub(time.Time{}).Nanoseconds()) / 1e9
		}

		// 计算开始时间和结束时间
		startTime := math.Max(dataReadyTime, nodeReadyTime)
		endTime := startTime + executionTime

		// 选择最早完成的节点
		if endTime < bestEndTime {
			bestNode = nodeIdx
			bestStartTime = startTime
			bestEndTime = endTime
		}
	}

	return bestNode, bestStartTime, bestEndTime
}

// calculateDataReadyTimeForCCM 计算考虑CCM的数据就绪时间
func (s *DAGScheduler) calculateDataReadyTimeForCCM(task DAGTask, nodeSchedules [][]DAGTaskSchedule, taskScheduleMap map[int]*DAGTaskSchedule, targetNodeIdx int) float64 {
	dataReadyTime := 0.0

	for _, depID := range task.Dependencies {
		if depSchedule, exists := taskScheduleMap[depID]; exists {
			depEndTime := depSchedule.EndTime.Sub(time.Time{}).Seconds()

			// 计算通信成本
			commCost := 0.0
			if depSchedule.NodeName != s.nodes[targetNodeIdx].NodeID {
				if commData, hasComm := task.CommunicationData[depID]; hasComm {
					// 找到依赖任务的节点索引
					depNodeIdx := s.findNodeIndexByName(depSchedule.NodeName)
					if depNodeIdx != -1 {
						commCost = commData / s.getActualNetworkBandwidth(depNodeIdx, targetNodeIdx)
					}
				}
			}

			readyTime := depEndTime + commCost
			if readyTime > dataReadyTime {
				dataReadyTime = readyTime
			}
		}
	}

	return dataReadyTime
}

// findNodeIndexByName 根据节点名称找到节点索引
func (s *DAGScheduler) findNodeIndexByName(nodeName string) int {
	for i, node := range s.nodes {
		if node.NodeID == nodeName {
			return i
		}
	}
	return -1
}

// updateCCM 更新Conflict-Aware Cost Matrix (论文公式3-4)
func (s *DAGScheduler) updateCCM(tasks []DAGTask, nodeSchedules [][]DAGTaskSchedule) {
	// 为每个节点检查冲突
	for nodeIdx := range s.nodes {
		schedules := nodeSchedules[nodeIdx]
		if len(schedules) < 2 {
			continue // 节点上任务数少于2个，无冲突
		}

		// 按优先级排序已调度的任务
		sort.Slice(schedules, func(i, j int) bool {
			return schedules[i].Priority > schedules[j].Priority
		})

		// 注意：CCM更新现在在initializeCCMAndDetectConflicts函数中完成
		// 这里保留原有的updateCCM函数结构以备将来扩展
	}
}

// checkPPCFTConflictCondition 检查PPCFT冲突条件 (论文公式3)
// CPM(τ_u,n_i) ∈ [CPM(τ_k,n_i), CPM(τ_k,n_i) + w̃_{k,i}] and R_u + R_k ≤ C_i[0:2]
func (s *DAGScheduler) checkPPCFTConflictCondition(taskK, taskU DAGTask, nodeIdx int) bool {
	// 检查时间冲突条件：CPM(τ_u,n_i) ∈ [CPM(τ_k,n_i), CPM(τ_k,n_i) + w̃_{k,i}]
	lowerBound := taskK.CPM[nodeIdx]
	execTimeK := taskK.ComputationCost / s.nodes[nodeIdx].ComputePower
	upperBound := taskK.CPM[nodeIdx] + execTimeK

	timeConflict := taskU.CPM[nodeIdx] >= lowerBound && taskU.CPM[nodeIdx] <= upperBound

	// 检查资源约束条件：R_u + R_k ≤ C_i[0:2] (CPU和内存)
	resourceConflict := (taskU.CPURequirement+taskK.CPURequirement <= s.nodes[nodeIdx].CPUCapacity) &&
		(taskU.MemoryRequirement+taskK.MemoryRequirement <= s.nodes[nodeIdx].MemoryCapacity)

	log.Printf("[PPCFT] 冲突检测 任务%d vs 任务%d 在处理器%d: 时间冲突=%t (%.4f ∈ [%.4f, %.4f]), 资源满足=%t",
		taskK.TaskID, taskU.TaskID, nodeIdx, timeConflict, taskU.CPM[nodeIdx], lowerBound, upperBound, resourceConflict)

	return timeConflict && resourceConflict
}

// updatePPCFTCCMValue 更新PPCFT的CCM值 (论文公式4)
// CCM(τ_k,n_i) = max(CPM(τ_k,n_i), CPM(τ_u,n_i) + w̃_{k,i})
func (s *DAGScheduler) updatePPCFTCCMValue(taskK *DAGTask, taskU DAGTask, nodeIdx int) {
	execTimeK := taskK.ComputationCost / s.nodes[nodeIdx].ComputePower
	newCCMValue := math.Max(taskK.CPM[nodeIdx], taskU.CPM[nodeIdx]+execTimeK)

	if newCCMValue > taskK.CCM[nodeIdx] {
		oldValue := taskK.CCM[nodeIdx]
		taskK.CCM[nodeIdx] = newCCMValue
		log.Printf("[PPCFT] 更新任务 %d 在处理器 %d 的CCM: %.4f -> %.4f (冲突任务: %d)",
			taskK.TaskID, nodeIdx, oldValue, newCCMValue, taskU.TaskID)
	}
}

// findTaskByID 根据TaskID找到任务指针
func (s *DAGScheduler) findTaskByID(tasks []DAGTask, taskID int) *DAGTask {
	for i := range tasks {
		if tasks[i].TaskID == taskID {
			return &tasks[i]
		}
	}
	return nil
}

// 注意：PPCFT现在直接使用HEFT的scheduleTasksToNodes函数
// 通过在findBestNode中使用EFT_CCM指标来实现PPCFT的处理器选择逻辑

// findAvailableTimeSlotForPPCFT 为PPCFT算法找到可用时间槽
func (s *DAGScheduler) findAvailableTimeSlotForPPCFT(dataReadyTime, execTime float64, nodeSchedule []DAGTaskSchedule) (float64, float64) {
	// 找到最晚的结束时间
	latestEndTime := dataReadyTime

	for _, schedule := range nodeSchedule {
		scheduleEndTime := schedule.EndTime.Sub(time.Time{}).Seconds()
		if scheduleEndTime > latestEndTime {
			latestEndTime = scheduleEndTime
		}
	}

	startTime := latestEndTime
	endTime := startTime + execTime

	return startTime, endTime
}

// =================== 旧的PPCFT实现代码已删除 ===================
// 新的PPCFT实现严格按照论文公式实现，包括：
// - CPM (Cost Prediction Matrix) - 公式1
// - HCPM (Historical Cost Prediction Matrix) - 公式2
// - CCM (Conflict-Aware Cost Matrix) - 公式3-4
// - 调和平均数任务优先级 - 公式5
// - EFT_CCM处理器选择 - 公式6

// scheduleWithPPCFTSimplified 简化的PPCFT算法实现
func (s *DAGScheduler) scheduleWithPPCFTSimplified(tasks []DAGTask) (*DAGScheduleResult, error) {
	startTime := time.Now()
	log.Printf("[PPCFT-简化] 开始PPCFT算法调度，任务数量: %d", len(tasks))

	// 计算CPM和调和平均数优先级
	err := s.computeCPM(tasks)
	if err != nil {
		log.Printf("[PPCFT-简化] CPM计算失败，回退到基础优先级: %v", err)
		// 回退到基础优先级计算
		s.calculateTaskPriorities(tasks)
	} else {
		s.computeHarmonicRankFromCPM(tasks)
		log.Printf("[PPCFT-简化] CPM和调和优先级计算完成")
	}

	// 按调和排序值排序任务
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		// 如果有调和排序值，使用它；否则使用RankUp
		if sortedTasks[i].HarmonicRank > 0 && sortedTasks[j].HarmonicRank > 0 {
			return sortedTasks[i].HarmonicRank > sortedTasks[j].HarmonicRank
		}
		return sortedTasks[i].RankUp > sortedTasks[j].RankUp
	})

	// 使用改进的调度策略
	nodeSchedules, err := s.scheduleTasksWithHEFTImproved(sortedTasks)
	if err != nil {
		return nil, fmt.Errorf("PPCFT任务调度失败: %v", err)
	}

	// 展平调度结果
	var allSchedules []DAGTaskSchedule
	for _, schedules := range nodeSchedules {
		allSchedules = append(allSchedules, schedules...)
	}

	// 计算调度指标
	makespan := s.calculateMakespan(allSchedules)
	criticalPath := s.findCriticalPath(tasks, allSchedules)
	avgUtilization := s.calculateAverageUtilization(allSchedules)

	log.Printf("[PPCFT-简化] 调度完成，Makespan: %v, 关键路径长度: %d", makespan, len(criticalPath))

	result := &DAGScheduleResult{
		Tasks:              allSchedules,
		Makespan:           makespan,
		CriticalPath:       criticalPath,
		AverageUtilization: avgUtilization,
		SchedulingTime:     time.Since(startTime),
		CreatedAt:          time.Now(),
	}

	return result, nil
}

// scheduleTasksWithHEFTImproved 改进的HEFT调度（考虑PPCFT优先级）
func (s *DAGScheduler) scheduleTasksWithHEFTImproved(tasks []DAGTask) ([][]DAGTaskSchedule, error) {
	// 使用HEFT的核心调度逻辑，但考虑PPCFT的优先级
	nodeSchedules := make([][]DAGTaskSchedule, len(s.nodes))
	for i := range nodeSchedules {
		nodeSchedules[i] = []DAGTaskSchedule{}
	}

	taskScheduleMap := make(map[int]*DAGTaskSchedule)

	for _, task := range tasks {
		baseTime := time.Time{}
		bestNode, bestStartTime, bestEndTime := s.findBestNode(task, nodeSchedules, taskScheduleMap, baseTime)

		if bestNode == -1 {
			log.Printf("[PPCFT-简化] 警告: 任务 %d 找不到合适的节点", task.TaskID)
			continue
		}

		// 创建任务调度
		priority := task.HarmonicRank
		if priority == 0 {
			priority = task.RankUp // 回退到RankUp
		}

		schedule := DAGTaskSchedule{
			TaskID:            task.TaskID,
			TaskName:          task.Name,
			NodeID:            fmt.Sprintf("node-%d", bestNode),
			NodeName:          s.nodes[bestNode].NodeID,
			StartTime:         bestStartTime,
			EndTime:           bestEndTime,
			Duration:          bestEndTime.Sub(bestStartTime),
			Priority:          priority,
			Dependencies:      task.Dependencies,
			CPUUsage:          task.CPURequirement,
			MemoryUsage:       task.MemoryRequirement,
			GPUUsage:          task.GPURequirement,
			CommunicationTime: 0,
			WaitTime:          0,
		}

		nodeSchedules[bestNode] = append(nodeSchedules[bestNode], schedule)
		taskScheduleMap[task.TaskID] = &nodeSchedules[bestNode][len(nodeSchedules[bestNode])-1]

		log.Printf("[PPCFT-简化] 任务 %d 分配到节点 %s，优先级: %.2f",
			task.TaskID, s.nodes[bestNode].NodeID, priority)
	}

	return nodeSchedules, nil
}

// scheduleWithPPCFTMinimal 最简化的PPCFT算法实现
func (s *DAGScheduler) scheduleWithPPCFTMinimal(tasks []DAGTask) (*DAGScheduleResult, error) {
	startTime := time.Now()
	log.Printf("[PPCFT-最简] 开始PPCFT算法调度，任务数量: %d", len(tasks))

	// 使用HEFT的基础优先级计算，但加入一些PPCFT特色
	err := s.calculateTaskPriorities(tasks)
	if err != nil {
		return nil, fmt.Errorf("计算任务优先级失败: %v", err)
	}

	// 为PPCFT添加一些优先级调整（模拟调和平均数效果）
	for i := range tasks {
		// 简单的PPCFT优先级调整：考虑任务的通信密集度
		commIntensity := 0.0
		for _, commData := range tasks[i].CommunicationData {
			commIntensity += commData
		}

		// 调整优先级：通信密集的任务获得更高优先级
		originalRank := tasks[i].RankUp
		tasks[i].RankUp = tasks[i].RankUp + commIntensity/1000.0
		tasks[i].HarmonicRank = tasks[i].RankUp // 设置调和排序值

		log.Printf("[PPCFT-最简] 任务 %d: 原优先级=%.2f, 通信强度=%.2f, 调整后=%.2f",
			tasks[i].TaskID, originalRank, commIntensity, tasks[i].RankUp)
	}

	// 按调整后的优先级排序
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].RankUp > sortedTasks[j].RankUp
	})

	// 使用HEFT的调度逻辑
	nodeSchedules, err := s.scheduleTasksWithHEFTImproved(sortedTasks)
	if err != nil {
		return nil, fmt.Errorf("PPCFT任务调度失败: %v", err)
	}

	// 展平调度结果
	var allSchedules []DAGTaskSchedule
	for _, schedules := range nodeSchedules {
		allSchedules = append(allSchedules, schedules...)
	}

	// 计算调度指标
	makespan := s.calculateMakespan(allSchedules)
	criticalPath := s.findCriticalPath(tasks, allSchedules)
	avgUtilization := s.calculateAverageUtilization(allSchedules)

	log.Printf("[PPCFT-最简] 调度完成，Makespan: %v, 关键路径长度: %d", makespan, len(criticalPath))

	result := &DAGScheduleResult{
		Tasks:              allSchedules,
		Makespan:           makespan,
		CriticalPath:       criticalPath,
		AverageUtilization: avgUtilization,
		SchedulingTime:     time.Since(startTime),
		CreatedAt:          time.Now(),
	}

	return result, nil
}

// printCPMTable 输出CPM计算结果表格
func (s *DAGScheduler) printCPMTable(tasks []DAGTask) {
	log.Printf("=== CPM (Cost Prediction Matrix) 计算结果 ===")

	// 表头
	header := "任务ID"
	for i, node := range s.nodes {
		header += fmt.Sprintf("\t节点%d(%s)", i, node.NodeID)
	}
	log.Printf(header)

	// 分隔线
	separator := "------"
	for range s.nodes {
		separator += "\t----------"
	}
	log.Printf(separator)

	// 按任务ID排序输出
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].TaskID < sortedTasks[j].TaskID
	})

	// 数据行
	for _, task := range sortedTasks {
		row := fmt.Sprintf("任务%d", task.TaskID)
		for nodeIdx := range s.nodes {
			if nodeIdx < len(task.CPM) {
				row += fmt.Sprintf("\t%.4f", task.CPM[nodeIdx])
			} else {
				row += "\t--"
			}
		}
		log.Printf(row)
	}
	log.Printf("=== CPM表格输出完成 ===")
}

// printHCPMTable 输出HCPM计算结果表格
func (s *DAGScheduler) printHCPMTable(tasks []DAGTask) {
	log.Printf("=== HCPM (Historical Cost Prediction Matrix) 计算结果 ===")

	// 表头
	header := "任务ID"
	for i, node := range s.nodes {
		header += fmt.Sprintf("\t节点%d(%s)", i, node.NodeID)
	}
	log.Printf(header)

	// 分隔线
	separator := "------"
	for range s.nodes {
		separator += "\t----------"
	}
	log.Printf(separator)

	// 按任务ID排序输出
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].TaskID < sortedTasks[j].TaskID
	})

	// 数据行
	for _, task := range sortedTasks {
		row := fmt.Sprintf("任务%d", task.TaskID)
		for nodeIdx := range s.nodes {
			if nodeIdx < len(task.HCPM) {
				row += fmt.Sprintf("\t%.4f", task.HCPM[nodeIdx])
			} else {
				row += "\t--"
			}
		}
		log.Printf(row)
	}
	log.Printf("=== HCPM表格输出完成 ===")
}

// printCCMTable 输出CCM计算结果表格
func (s *DAGScheduler) printCCMTable(tasks []DAGTask) {
	log.Printf("=== CCM (Conflict Cost Matrix) 计算结果 ===")

	// 表头
	header := "任务ID"
	for i, node := range s.nodes {
		header += fmt.Sprintf("\t节点%d(%s)", i, node.NodeID)
	}
	log.Printf(header)

	// 分隔线
	separator := "------"
	for range s.nodes {
		separator += "\t----------"
	}
	log.Printf(separator)

	// 按任务ID排序输出
	sortedTasks := make([]DAGTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].TaskID < sortedTasks[j].TaskID
	})

	// 数据行
	for _, task := range sortedTasks {
		row := fmt.Sprintf("任务%d", task.TaskID)
		for nodeIdx := range s.nodes {
			if nodeIdx < len(task.CCM) {
				row += fmt.Sprintf("\t%.4f", task.CCM[nodeIdx])
			} else {
				row += "\t--"
			}
		}
		log.Printf(row)
	}
	log.Printf("=== CCM表格输出完成 ===")
}
