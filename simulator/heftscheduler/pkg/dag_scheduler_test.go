package pkg

import (
	"testing"
	"time"
	"fmt"
)

// TestDAGScheduler 测试DAG调度器
func TestDAGScheduler(t *testing.T) {
	// 创建测试节点
	nodes := []NodePerformanceProfile{
		{
			NodeID:           "node-1",
			ComputePower:     1.0,
			NetworkLatency:   10.0,
			NetworkBandwidth: 100.0,
			CPUCapacity:      4000,
			MemoryCapacity:   8192,
			GPUCapacity:      0,
			NetworkMatrix: [][]float64{
				{0, 5, 20},
				{5, 0, 15},
				{20, 15, 0},
			},
			NodeIndex: 0,
		},
		{
			NodeID:           "node-2",
			ComputePower:     2.0,
			NetworkLatency:   8.0,
			NetworkBandwidth: 100.0,
			CPUCapacity:      8000,
			MemoryCapacity:   16384,
			GPUCapacity:      0,
			NetworkMatrix: [][]float64{
				{0, 5, 20},
				{5, 0, 15},
				{20, 15, 0},
			},
			NodeIndex: 1,
		},
		{
			NodeID:           "node-3",
			ComputePower:     0.5,
			NetworkLatency:   20.0,
			NetworkBandwidth: 100.0,
			CPUCapacity:      2000,
			MemoryCapacity:   4096,
			GPUCapacity:      0,
			NetworkMatrix: [][]float64{
				{0, 5, 20},
				{5, 0, 15},
				{20, 15, 0},
			},
			NodeIndex: 2,
		},
	}

	// 创建测试任务
	tasks := []DAGTask{
		{
			TaskID:          1,
			Name:            "Task1",
			ComputationCost: 100.0,
			Dependencies:    []int{},
			CommunicationData: map[int]float64{
				2: 50.0, // 向Task2发送50MB数据
			},
		},
		{
			TaskID:          2,
			Name:            "Task2",
			ComputationCost: 80.0,
			Dependencies:    []int{1},
			CommunicationData: map[int]float64{
				3: 30.0, // 向Task3发送30MB数据
			},
		},
		{
			TaskID:          3,
			Name:            "Task3",
			ComputationCost: 60.0,
			Dependencies:    []int{2},
			CommunicationData: map[int]float64{},
		},
	}

	// 创建调度器
	scheduler := NewDAGScheduler(nodes, "heft")

	// 执行调度
	result, err := scheduler.ScheduleDAG(tasks)
	if err != nil {
		t.Fatalf("调度失败: %v", err)
	}

	// 验证结果
	if len(result.Tasks) != len(tasks) {
		t.Errorf("调度结果任务数量不匹配: 期望 %d, 实际 %d", len(tasks), len(result.Tasks))
	}

	// 打印调度结果用于调试
	fmt.Printf("\n=== 调度结果 ===\n")
	fmt.Printf("算法: HEFT\n")
	fmt.Printf("总完成时间: %v\n", result.Makespan)
	fmt.Printf("平均利用率: %.2f%%\n", result.AverageUtilization*100)
	fmt.Printf("\n任务调度详情:\n")
	
	for _, task := range result.Tasks {
		fmt.Printf("任务 %d: 节点=%s, 开始=%s, 结束=%s, 持续时间=%v\n",
			task.TaskID,
			task.NodeName,
			task.StartTime.Format("15:04:05.000"),
			task.EndTime.Format("15:04:05.000"),
			task.EndTime.Sub(task.StartTime))
	}

	// 验证依赖关系
	for i, task := range result.Tasks {
		for _, depID := range tasks[i].Dependencies {
			// 找到依赖任务的调度结果
			var depTask *DAGTaskSchedule
			for j := range result.Tasks {
				if result.Tasks[j].TaskID == depID {
					depTask = &result.Tasks[j]
					break
				}
			}
			
			if depTask == nil {
				t.Errorf("找不到依赖任务 %d", depID)
				continue
			}

			// 验证依赖任务在当前任务之前完成
			if !depTask.EndTime.Before(task.StartTime) && !depTask.EndTime.Equal(task.StartTime) {
				t.Errorf("依赖关系违反: 任务%d (结束:%s) 应该在任务%d (开始:%s) 之前完成",
					depTask.TaskID, depTask.EndTime.Format("15:04:05.000"),
					task.TaskID, task.StartTime.Format("15:04:05.000"))
			}
		}
	}
}

// TestFindBestNode 测试findBestNode函数
func TestFindBestNode(t *testing.T) {
	nodes := []NodePerformanceProfile{
		{NodeID: "node-1", ComputePower: 1.0, NetworkBandwidth: 100.0},
		{NodeID: "node-2", ComputePower: 2.0, NetworkBandwidth: 100.0},
	}

	scheduler := NewDAGScheduler(nodes, "heft")
	
	task := DAGTask{
		TaskID:          1,
		ComputationCost: 100.0,
		Dependencies:    []int{},
	}

	nodeSchedules := make([][]DAGTaskSchedule, len(nodes))
	taskScheduleMap := make(map[int]*DAGTaskSchedule)
	baseTime := time.Now()

	// 测试findBestNode
	bestNode, startTime, endTime := scheduler.findBestNode(task, nodeSchedules, taskScheduleMap, baseTime)
	
	fmt.Printf("\n=== findBestNode 测试结果 ===\n")
	fmt.Printf("最佳节点: %d (%s)\n", bestNode, nodes[bestNode].NodeID)
	fmt.Printf("开始时间: %s\n", startTime.Format("15:04:05.000"))
	fmt.Printf("结束时间: %s\n", endTime.Format("15:04:05.000"))
	fmt.Printf("执行时长: %v\n", endTime.Sub(startTime))

	// 验证选择了计算能力更强的节点
	if bestNode != 1 { // node-2 应该被选中，因为计算能力更强
		t.Errorf("期望选择节点1 (node-2), 但选择了节点%d", bestNode)
	}
}

// TestCommunicationTime 测试通信时间计算
func TestCommunicationTime(t *testing.T) {
	nodes := []NodePerformanceProfile{
		{
			NodeID: "node-1",
			NetworkBandwidth: 100.0,
			NetworkMatrix: [][]float64{
				{0, 5, 20},
				{5, 0, 15},
				{20, 15, 0},
			},
			NodeIndex: 0,
		},
		{
			NodeID: "node-2", 
			NetworkBandwidth: 100.0,
			NetworkMatrix: [][]float64{
				{0, 5, 20},
				{5, 0, 15},
				{20, 15, 0},
			},
			NodeIndex: 1,
		},
	}

	scheduler := NewDAGScheduler(nodes, "heft")
	
	// 测试同节点通信（应该为0）
	commTime1 := scheduler.calculateCommunicationTime(100.0, "node-1", "node-1")
	fmt.Printf("同节点通信时间: %v\n", commTime1)
	
	// 测试不同节点通信
	commTime2 := scheduler.calculateCommunicationTime(100.0, "node-1", "node-2")
	fmt.Printf("node-1 到 node-2 通信时间: %v\n", commTime2)
	
	if commTime1 != 0 {
		t.Errorf("同节点通信时间应该为0，但得到 %v", commTime1)
	}
	
	if commTime2 == 0 {
		t.Errorf("不同节点通信时间不应该为0")
	}
}
