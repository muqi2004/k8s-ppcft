package pkg

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// MatrixParser 矩阵文件解析器
type MatrixParser struct{}

// NewMatrixParser 创建矩阵解析器
func NewMatrixParser() *MatrixParser {
	return &MatrixParser{}
}

// ParseDependencyMatrix 解析依赖关系矩阵
// 格式:
// 第一行: 任务数量 n
// 接下来n行n列: 通信传输量矩阵
// matrix[i][j] = 任务i到任务j的数据传输量(MB)
func (p *MatrixParser) ParseDependencyMatrix(content string) (*DAGMatrix, error) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) < 1 {
		return nil, fmt.Errorf("依赖矩阵文件为空")
	}

	// 解析任务数量
	taskCount, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return nil, fmt.Errorf("解析任务数量失败: %v", err)
	}

	if len(lines) < taskCount+1 {
		return nil, fmt.Errorf("矩阵行数不足，期望 %d 行，实际 %d 行", taskCount+1, len(lines))
	}

	// 初始化矩阵
	matrix := make([][]float64, taskCount)
	for i := range matrix {
		matrix[i] = make([]float64, taskCount)
	}

	// 解析矩阵数据
	for i := 0; i < taskCount; i++ {
		row := strings.Fields(strings.TrimSpace(lines[i+1]))
		if len(row) != taskCount {
			return nil, fmt.Errorf("第 %d 行列数不正确，期望 %d 列，实际 %d 列", i+1, taskCount, len(row))
		}

		for j := 0; j < taskCount; j++ {
			value, err := strconv.ParseFloat(row[j], 64)
			if err != nil {
				return nil, fmt.Errorf("解析矩阵元素 [%d][%d] 失败: %v", i, j, err)
			}
			matrix[i][j] = value
		}
	}

	return &DAGMatrix{
		TaskCount: taskCount,
		Matrix:    matrix,
	}, nil
}

// ParsePerformanceMatrix 解析任务性能矩阵
// 格式:
// 第一行: 任务数量 n
// 接下来n行，每行格式: taskId computationCost cpuRequirement memoryRequirement gpuRequirement dockerImage
func (p *MatrixParser) ParsePerformanceMatrix(content string) (*TaskPerformanceMatrix, error) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) < 1 {
		return nil, fmt.Errorf("性能矩阵文件为空")
	}

	// 解析任务数量
	taskCount, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return nil, fmt.Errorf("解析任务数量失败: %v", err)
	}

	if len(lines) < taskCount+1 {
		return nil, fmt.Errorf("性能矩阵行数不足，期望 %d 行，实际 %d 行", taskCount+1, len(lines))
	}

	tasks := make([]TaskPerformanceData, taskCount)

	// 解析每个任务的性能数据
	for i := 0; i < taskCount; i++ {
		fields := strings.Fields(strings.TrimSpace(lines[i+1]))
		if len(fields) < 6 {
			return nil, fmt.Errorf("第 %d 行字段数不足，期望至少6个字段，实际 %d 个", i+1, len(fields))
		}

		// 解析任务ID
		taskID, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("解析任务ID失败 (行 %d): %v", i+1, err)
		}

		// 解析计算成本
		computationCost, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return nil, fmt.Errorf("解析计算成本失败 (行 %d): %v", i+1, err)
		}

		// 解析CPU需求
		cpuReq, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析CPU需求失败 (行 %d): %v", i+1, err)
		}

		// 解析内存需求
		memoryReq, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析内存需求失败 (行 %d): %v", i+1, err)
		}

		// 解析GPU需求
		gpuReq, err := strconv.ParseInt(fields[4], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析GPU需求失败 (行 %d): %v", i+1, err)
		}

		// Docker镜像名
		dockerImage := fields[5]

		tasks[i] = TaskPerformanceData{
			TaskID:            taskID,
			ComputationCost:   computationCost,
			MemoryRequirement: memoryReq,
			CPURequirement:    cpuReq,
			GPURequirement:    gpuReq,
			DockerImage:       dockerImage,
		}
	}

	return &TaskPerformanceMatrix{
		TaskCount: taskCount,
		Tasks:     tasks,
	}, nil
}

// BuildDAGTasks 构建DAG任务图
func (p *MatrixParser) BuildDAGTasks(depMatrix *DAGMatrix, perfMatrix *TaskPerformanceMatrix) ([]DAGTask, error) {
	if depMatrix.TaskCount != perfMatrix.TaskCount {
		return nil, fmt.Errorf("依赖矩阵和性能矩阵的任务数量不匹配: %d vs %d",
			depMatrix.TaskCount, perfMatrix.TaskCount)
	}

	taskCount := depMatrix.TaskCount
	tasks := make([]DAGTask, taskCount)

	// 构建任务基本信息
	for i := 0; i < taskCount; i++ {
		perfData := perfMatrix.Tasks[i]

		// 构建依赖关系
		dependencies := []int{}
		communicationData := make(map[int]float64)

		for j := 0; j < taskCount; j++ {
			// 如果matrix[j][i] > 0，说明任务j向任务i发送数据，因此任务i依赖任务j
			if depMatrix.Matrix[j][i] > 0 {
				dependencies = append(dependencies, j)
				communicationData[j] = depMatrix.Matrix[j][i]
			}
		}

		tasks[i] = DAGTask{
			TaskID:            perfData.TaskID,
			Name:              fmt.Sprintf("Task_%d", perfData.TaskID),
			ComputationCost:   perfData.ComputationCost,
			MemoryRequirement: perfData.MemoryRequirement,
			CPURequirement:    perfData.CPURequirement,
			GPURequirement:    perfData.GPURequirement,
			DockerImage:       perfData.DockerImage,
			Dependencies:      dependencies,
			CommunicationData: communicationData,
		}
	}

	return tasks, nil
}

// ValidateDAG 验证DAG的有效性（检查是否有环）
func (p *MatrixParser) ValidateDAG(tasks []DAGTask) error {
	taskCount := len(tasks)

	// 使用拓扑排序检查是否有环
	inDegree := make([]int, taskCount)

	// 计算入度
	for _, task := range tasks {
		for _, dep := range task.Dependencies {
			if dep >= 0 && dep < taskCount {
				inDegree[task.TaskID]++
			}
		}
	}

	// 拓扑排序
	queue := []int{}
	for i := 0; i < taskCount; i++ {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	processedCount := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		processedCount++

		// 找到当前任务的所有后继任务
		for _, task := range tasks {
			for _, dep := range task.Dependencies {
				if dep == current {
					inDegree[task.TaskID]--
					if inDegree[task.TaskID] == 0 {
						queue = append(queue, task.TaskID)
					}
				}
			}
		}
	}

	if processedCount != taskCount {
		return fmt.Errorf("DAG中存在环，无法进行调度")
	}

	return nil
}

// GenerateSampleDependencyMatrix 生成示例依赖矩阵
func (p *MatrixParser) GenerateSampleDependencyMatrix() string {
	return `5
0 10 0 0 0
0 0 20 15 0
0 0 0 0 25
0 0 0 0 30
0 0 0 0 0`
}

// GenerateSamplePerformanceMatrix 生成示例性能矩阵
func (p *MatrixParser) GenerateSamplePerformanceMatrix() string {
	return `5
0 100.0 512 200 ubuntu:20.04
1 150.0 1024 300 python:3.9
2 80.0 256 150 nginx:latest
3 200.0 2048 500 redis:6.2
4 120.0 512 250 node:16`
}

// ParseFromScanner 从Scanner解析矩阵（用于处理大文件）
func (p *MatrixParser) ParseFromScanner(scanner *bufio.Scanner, matrixType string) (interface{}, error) {
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	content := strings.Join(lines, "\n")

	switch matrixType {
	case "dependency":
		return p.ParseDependencyMatrix(content)
	case "performance":
		return p.ParsePerformanceMatrix(content)
	default:
		return nil, fmt.Errorf("未知的矩阵类型: %s", matrixType)
	}
}
