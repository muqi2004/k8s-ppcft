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
	nodeSchedules, err := s.scheduleTasksWithHEFT(sortedTasks)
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
