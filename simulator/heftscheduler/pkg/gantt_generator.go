package pkg

import (
	"sort"
	"time"
)

// GanttGenerator 甘特图数据生成器
type GanttGenerator struct{}

// NewGanttGenerator 创建甘特图生成器
func NewGanttGenerator() *GanttGenerator {
	return &GanttGenerator{}
}

// GenerateGanttChart 生成甘特图数据
func (g *GanttGenerator) GenerateGanttChart(scheduleResult *DAGScheduleResult, 
	nodes []NodePerformanceProfile) *GanttChartData {
	
	// 生成时间轴
	timeline := g.generateTimeline(scheduleResult.Tasks)
	
	// 生成节点信息
	nodeInfos := g.generateNodeInfos(nodes, scheduleResult.Tasks)
	
	// 生成调度摘要
	summary := g.generateSummary(scheduleResult, nodes)
	
	return &GanttChartData{
		Timeline:     timeline,
		Nodes:        nodeInfos,
		Summary:      summary,
		CriticalPath: scheduleResult.CriticalPath,
	}
}

// generateTimeline 生成时间轴数据
func (g *GanttGenerator) generateTimeline(tasks []DAGTaskSchedule) []TimeSlot {
	if len(tasks) == 0 {
		return []TimeSlot{}
	}
	
	// 收集所有时间点并去重
	timePoints := make(map[time.Time]bool)
	for _, task := range tasks {
		timePoints[task.StartTime] = true
		timePoints[task.EndTime] = true
	}
	
	// 排序时间点
	sortedTimes := make([]time.Time, 0, len(timePoints))
	for t := range timePoints {
		sortedTimes = append(sortedTimes, t)
	}
	sort.Slice(sortedTimes, func(i, j int) bool {
		return sortedTimes[i].Before(sortedTimes[j])
	})
	
	// 处理相同时间戳的问题：为相同时间的事件添加微小偏移
	processedTimes := g.resolveTimeConflicts(sortedTimes)
	
	// 生成时间片
	timeline := make([]TimeSlot, 0, len(processedTimes)-1)
	for i := 0; i < len(processedTimes)-1; i++ {
		startTime := processedTimes[i]
		endTime := processedTimes[i+1]
		
		// 找到在这个时间片内运行的任务
		slotTasks := []TimeSlotTask{}
		for _, task := range tasks {
			if !task.StartTime.After(startTime) && !task.EndTime.Before(endTime) {
				status := "running"
				if task.StartTime.Equal(startTime) || task.StartTime.Sub(startTime).Abs() < time.Millisecond {
					status = "starting"
				} else if task.EndTime.Equal(endTime) || task.EndTime.Sub(endTime).Abs() < time.Millisecond {
					status = "finishing"
				}
				
				slotTasks = append(slotTasks, TimeSlotTask{
					TaskID:      task.TaskID,
					TaskName:    task.TaskName,
					NodeName:    task.NodeName,
					CPUUsage:    task.CPUUsage,
					MemoryUsage: task.MemoryUsage,
					GPUUsage:    task.GPUUsage, // 添加GPU使用信息
					Status:      status,
				})
			}
		}
		
		timeline = append(timeline, TimeSlot{
			StartTime: startTime,
			EndTime:   endTime,
			Duration:  endTime.Sub(startTime),
			Tasks:     slotTasks,
		})
	}
	
	return timeline
}

// resolveTimeConflicts 解决时间冲突，为相同时间戳添加微小偏移
func (g *GanttGenerator) resolveTimeConflicts(sortedTimes []time.Time) []time.Time {
	if len(sortedTimes) <= 1 {
		return sortedTimes
	}
	
	processedTimes := make([]time.Time, 0, len(sortedTimes))
	processedTimes = append(processedTimes, sortedTimes[0])
	
	for i := 1; i < len(sortedTimes); i++ {
		currentTime := sortedTimes[i]
		lastTime := processedTimes[len(processedTimes)-1]
		
		// 如果当前时间与前一个时间相同或非常接近，添加微小偏移
		if currentTime.Equal(lastTime) || currentTime.Sub(lastTime) < time.Millisecond {
			// 添加1毫秒的偏移，确保时间轴上有区别
			adjustedTime := lastTime.Add(time.Millisecond)
			processedTimes = append(processedTimes, adjustedTime)
		} else {
			processedTimes = append(processedTimes, currentTime)
		}
	}
	
	return processedTimes
}

// generateNodeInfos 生成节点信息
func (g *GanttGenerator) generateNodeInfos(nodes []NodePerformanceProfile, 
	tasks []DAGTaskSchedule) []NodeInfo {
	
	nodeInfos := make([]NodeInfo, len(nodes))
	
	for i, node := range nodes {
		// 找到在该节点上执行的任务
		nodeTasks := []ScheduledTask{}
		totalCPUUsed := int64(0)
		totalMemoryUsed := int64(0)
		
		for _, task := range tasks {
			if task.NodeName == node.NodeID {
				nodeTasks = append(nodeTasks, ScheduledTask{
					TaskID:    task.TaskID,
					StartTime: task.StartTime,
					EndTime:   task.EndTime,
					Duration:  task.Duration,
				})
				
				totalCPUUsed += task.CPUUsage
				totalMemoryUsed += task.MemoryUsage
			}
		}
		
		nodeInfos[i] = NodeInfo{
			Node:            &nodes[i],
			NodeID:          node.NodeID,
			ComputePower:    node.ComputePower,
			NetworkLatency:  node.NetworkLatency,
			CPUCapacity:     node.CPUCapacity,
			MemoryCapacity:  node.MemoryCapacity,
			CPUAllocated:    totalCPUUsed,
			MemoryAllocated: totalMemoryUsed,
			ScheduledTasks:  nodeTasks,
		}
	}
	
	return nodeInfos
}

// generateSummary 生成调度摘要
func (g *GanttGenerator) generateSummary(scheduleResult *DAGScheduleResult, 
	nodes []NodePerformanceProfile) SchedulingSummary {
	
	parallelismDegree := g.calculateParallelismDegree(scheduleResult.Tasks)
	
	return SchedulingSummary{
		TotalTasks:          len(scheduleResult.Tasks),
		TotalNodes:          len(nodes),
		Makespan:           scheduleResult.Makespan,
		AverageUtilization: scheduleResult.AverageUtilization,
		CriticalPathLength: len(scheduleResult.CriticalPath),
		ParallelismDegree:  parallelismDegree,
	}
}

// calculateParallelismDegree 计算并行度
func (g *GanttGenerator) calculateParallelismDegree(tasks []DAGTaskSchedule) float64 {
	if len(tasks) == 0 {
		return 0.0
	}
	
	// 收集所有时间点
	timePoints := make(map[time.Time]bool)
	for _, task := range tasks {
		timePoints[task.StartTime] = true
		timePoints[task.EndTime] = true
	}
	
	// 排序时间点
	sortedTimes := make([]time.Time, 0, len(timePoints))
	for t := range timePoints {
		sortedTimes = append(sortedTimes, t)
	}
	sort.Slice(sortedTimes, func(i, j int) bool {
		return sortedTimes[i].Before(sortedTimes[j])
	})
	
	// 计算每个时间片的并行任务数
	totalParallelism := 0
	totalTimeSlots := len(sortedTimes) - 1
	
	for i := 0; i < len(sortedTimes)-1; i++ {
		startTime := sortedTimes[i]
		endTime := sortedTimes[i+1]
		
		parallelTasks := 0
		for _, task := range tasks {
			if !task.StartTime.After(startTime) && !task.EndTime.Before(endTime) {
				parallelTasks++
			}
		}
		
		totalParallelism += parallelTasks
	}
	
	if totalTimeSlots == 0 {
		return 0.0
	}
	
	return float64(totalParallelism) / float64(totalTimeSlots)
}

// GenerateResourceUtilizationChart 生成资源利用率图表数据
func (g *GanttGenerator) GenerateResourceUtilizationChart(scheduleResult *DAGScheduleResult, 
	nodes []NodePerformanceProfile) map[string]interface{} {
	
	// CPU利用率时间序列
	cpuUtilization := g.generateCPUUtilizationTimeSeries(scheduleResult.Tasks, nodes)
	
	// 内存利用率时间序列
	memoryUtilization := g.generateMemoryUtilizationTimeSeries(scheduleResult.Tasks, nodes)
	
	// 网络利用率（基于通信数据）
	networkUtilization := g.generateNetworkUtilizationTimeSeries(scheduleResult.Tasks)
	
	return map[string]interface{}{
		"cpu":     cpuUtilization,
		"memory":  memoryUtilization,
		"network": networkUtilization,
	}
}

// generateCPUUtilizationTimeSeries 生成CPU利用率时间序列
func (g *GanttGenerator) generateCPUUtilizationTimeSeries(tasks []DAGTaskSchedule, 
	nodes []NodePerformanceProfile) []map[string]interface{} {
	
	nodeMap := make(map[string]NodePerformanceProfile)
	for _, node := range nodes {
		nodeMap[node.NodeID] = node
	}
	
	// 收集时间点
	timePoints := make(map[time.Time]bool)
	for _, task := range tasks {
		timePoints[task.StartTime] = true
		timePoints[task.EndTime] = true
	}
	
	sortedTimes := make([]time.Time, 0, len(timePoints))
	for t := range timePoints {
		sortedTimes = append(sortedTimes, t)
	}
	sort.Slice(sortedTimes, func(i, j int) bool {
		return sortedTimes[i].Before(sortedTimes[j])
	})
	
	// 生成每个时间点的CPU利用率
	utilizationData := []map[string]interface{}{}
	
	for _, timePoint := range sortedTimes {
		nodeUtilization := make(map[string]float64)
		
		for _, node := range nodes {
			totalUsed := int64(0)
			for _, task := range tasks {
				if task.NodeName == node.NodeID && 
					!task.StartTime.After(timePoint) && !task.EndTime.Before(timePoint) {
					totalUsed += task.CPUUsage
				}
			}
			
			utilization := 0.0
			if node.CPUCapacity > 0 {
				utilization = float64(totalUsed) / float64(node.CPUCapacity) * 100
			}
			nodeUtilization[node.NodeID] = utilization
		}
		
		utilizationData = append(utilizationData, map[string]interface{}{
			"time":  timePoint.Format("15:04:05"),
			"nodes": nodeUtilization,
		})
	}
	
	return utilizationData
}

// generateMemoryUtilizationTimeSeries 生成内存利用率时间序列
func (g *GanttGenerator) generateMemoryUtilizationTimeSeries(tasks []DAGTaskSchedule, 
	nodes []NodePerformanceProfile) []map[string]interface{} {
	
	// 收集时间点
	timePoints := make(map[time.Time]bool)
	for _, task := range tasks {
		timePoints[task.StartTime] = true
		timePoints[task.EndTime] = true
	}
	
	sortedTimes := make([]time.Time, 0, len(timePoints))
	for t := range timePoints {
		sortedTimes = append(sortedTimes, t)
	}
	sort.Slice(sortedTimes, func(i, j int) bool {
		return sortedTimes[i].Before(sortedTimes[j])
	})
	
	// 生成每个时间点的内存利用率
	utilizationData := []map[string]interface{}{}
	
	for _, timePoint := range sortedTimes {
		nodeUtilization := make(map[string]float64)
		
		for _, node := range nodes {
			totalUsed := int64(0)
			for _, task := range tasks {
				if task.NodeName == node.NodeID && 
					!task.StartTime.After(timePoint) && !task.EndTime.Before(timePoint) {
					totalUsed += task.MemoryUsage
				}
			}
			
			utilization := 0.0
			if node.MemoryCapacity > 0 {
				utilization = float64(totalUsed) / float64(node.MemoryCapacity) * 100
			}
			nodeUtilization[node.NodeID] = utilization
		}
		
		utilizationData = append(utilizationData, map[string]interface{}{
			"time":  timePoint.Format("15:04:05"),
			"nodes": nodeUtilization,
		})
	}
	
	return utilizationData
}

// generateNetworkUtilizationTimeSeries 生成网络利用率时间序列
func (g *GanttGenerator) generateNetworkUtilizationTimeSeries(tasks []DAGTaskSchedule) []map[string]interface{} {
	// 简化版本：基于通信时间计算网络利用率
	utilizationData := []map[string]interface{}{}
	
	for _, task := range tasks {
		if task.CommunicationTime > 0 {
			utilizationData = append(utilizationData, map[string]interface{}{
				"time":     task.StartTime.Format("15:04:05"),
				"taskId":   task.TaskID,
				"duration": task.CommunicationTime.Seconds(),
			})
		}
	}
	
	return utilizationData
}

// GenerateSchedulingMetrics 生成调度指标
func (g *GanttGenerator) GenerateSchedulingMetrics(scheduleResult *DAGScheduleResult) map[string]interface{} {
	metrics := map[string]interface{}{
		"makespan":            scheduleResult.Makespan.Seconds(),
		"averageUtilization":  scheduleResult.AverageUtilization,
		"criticalPathLength":  len(scheduleResult.CriticalPath),
		"schedulingTime":      scheduleResult.SchedulingTime.Milliseconds(),
		"totalTasks":          len(scheduleResult.Tasks),
	}
	
	// 计算任务分布
	taskDistribution := make(map[string]int)
	for _, task := range scheduleResult.Tasks {
		taskDistribution[task.NodeName]++
	}
	metrics["taskDistribution"] = taskDistribution
	
	// 计算平均等待时间
	totalWaitTime := time.Duration(0)
	for _, task := range scheduleResult.Tasks {
		totalWaitTime += task.WaitTime
	}
	if len(scheduleResult.Tasks) > 0 {
		metrics["averageWaitTime"] = totalWaitTime.Seconds() / float64(len(scheduleResult.Tasks))
	}
	
	// 计算平均通信时间
	totalCommTime := time.Duration(0)
	for _, task := range scheduleResult.Tasks {
		totalCommTime += task.CommunicationTime
	}
	if len(scheduleResult.Tasks) > 0 {
		metrics["averageCommunicationTime"] = totalCommTime.Seconds() / float64(len(scheduleResult.Tasks))
	}
	
	return metrics
}
