package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// DAGAPIHandler DAG调度API处理器
type DAGAPIHandler struct {
	parser         *MatrixParser
	ganttGenerator *GanttGenerator
	k8sClient      kubernetes.Interface
}

// NewDAGAPIHandler 创建API处理器
func NewDAGAPIHandler() (*DAGAPIHandler, error) {
	// 创建Kubernetes客户端
	config, err := rest.InClusterConfig()
	if err != nil {
		// 如果不在集群内，尝试使用默认配置
		log.Printf("无法获取集群内配置，使用默认配置: %v", err)
		config = &rest.Config{
			Host: "http://localhost:3131", // 模拟器API地址
		}
	}

	k8sClient, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("创建Kubernetes客户端失败: %v", err)
	}

	return &DAGAPIHandler{
		parser:         NewMatrixParser(),
		ganttGenerator: NewGanttGenerator(),
		k8sClient:      k8sClient,
	}, nil
}

// HandleDAGUpload 处理DAG文件上传和调度
func (h *DAGAPIHandler) HandleDAGUpload(w http.ResponseWriter, r *http.Request) {
	// 设置CORS头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		h.sendErrorResponse(w, "只支持POST方法", http.StatusMethodNotAllowed)
		return
	}

	// 解析multipart form
	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
		h.sendErrorResponse(w, fmt.Sprintf("解析表单失败: %v", err), http.StatusBadRequest)
		return
	}

	// 读取依赖矩阵文件
	depMatrix, err := h.readFileFromForm(r, "dependencyMatrix")
	if err != nil {
		h.sendErrorResponse(w, fmt.Sprintf("读取依赖矩阵文件失败: %v", err), http.StatusBadRequest)
		return
	}

	// 读取性能矩阵文件
	perfMatrix, err := h.readFileFromForm(r, "performanceMatrix")
	if err != nil {
		h.sendErrorResponse(w, fmt.Sprintf("读取性能矩阵文件失败: %v", err), http.StatusBadRequest)
		return
	}

	// 获取调度算法参数
	algorithm := r.FormValue("algorithm")
	if algorithm == "" {
		algorithm = "heft" // 默认使用HEFT
	}

	// 读取集群配置文件（可选）
	var clusterConfig []byte
	clusterConfigStr, err := h.readFileFromForm(r, "clusterConfig")
	if err != nil {
		// 集群配置文件是可选的，如果没有则使用默认配置
		log.Printf("未提供集群配置文件，将使用Kubernetes集群中的节点信息: %v", err)
		clusterConfig = nil
	} else {
		clusterConfig = []byte(clusterConfigStr)
	}

	// 处理DAG调度
	response, err := h.processDAGScheduling([]byte(depMatrix), []byte(perfMatrix), clusterConfig, algorithm)
	if err != nil {
		h.sendErrorResponse(w, fmt.Sprintf("DAG调度失败: %v", err), http.StatusInternalServerError)
		return
	}

	// 返回结果
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleSampleFiles 提供示例文件
func (h *DAGAPIHandler) HandleSampleFiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	fileType := r.URL.Query().Get("type")

	var content string
	switch fileType {
	case "dependency":
		content = h.parser.GenerateSampleDependencyMatrix()
	case "performance":
		content = h.parser.GenerateSamplePerformanceMatrix()
	default:
		h.sendErrorResponse(w, "未知的文件类型", http.StatusBadRequest)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"content": content,
		"type":    fileType,
	}

	json.NewEncoder(w).Encode(response)
}

// HandleSchedulingHistory 获取调度历史
func (h *DAGAPIHandler) HandleSchedulingHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// 这里可以实现调度历史的存储和检索
	// 暂时返回空列表
	response := map[string]interface{}{
		"success": true,
		"history": []interface{}{},
	}

	json.NewEncoder(w).Encode(response)
}

// HandleNodePerformance 获取节点性能信息
func (h *DAGAPIHandler) HandleNodePerformance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// 从Kubernetes获取节点信息
	nodes, err := h.getNodePerformanceProfiles()
	if err != nil {
		h.sendErrorResponse(w, fmt.Sprintf("获取节点信息失败: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"nodes":   nodes,
	}

	json.NewEncoder(w).Encode(response)
}

// readFileFromForm 从表单中读取文件内容
func (h *DAGAPIHandler) readFileFromForm(r *http.Request, fieldName string) (string, error) {
	file, _, err := r.FormFile(fieldName)
	if err != nil {
		return "", fmt.Errorf("获取文件失败: %v", err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("读取文件内容失败: %v", err)
	}

	return string(content), nil
}

// processDAGScheduling 处理DAG调度
func (h *DAGAPIHandler) processDAGScheduling(depMatrixContent, perfMatrixContent []byte, clusterConfigContent []byte, algorithm string) (*DAGUploadResponse, error) {
	// 解析矩阵文件
	depMatrix, err := h.parser.ParseDependencyMatrix(string(depMatrixContent))
	if err != nil {
		return nil, fmt.Errorf("解析依赖矩阵失败: %v", err)
	}

	perfMatrix, err := h.parser.ParsePerformanceMatrix(string(perfMatrixContent))
	if err != nil {
		return nil, fmt.Errorf("解析性能矩阵失败: %v", err)
	}

	// 构建DAG任务图
	tasks, err := h.parser.BuildDAGTasks(depMatrix, perfMatrix)
	if err != nil {
		return nil, fmt.Errorf("构建DAG任务图失败: %v", err)
	}

	// 验证DAG
	err = h.parser.ValidateDAG(tasks)
	if err != nil {
		return nil, fmt.Errorf("DAG验证失败: %v", err)
	}

	// 获取节点性能信息
	var nodes []NodePerformanceProfile
	if clusterConfigContent != nil {
		// 使用上传的集群配置文件
		nodes, err = h.parseClusterConfig(clusterConfigContent)
		if err != nil {
			return nil, fmt.Errorf("解析集群配置文件失败: %v", err)
		}
	} else {
		// 使用Kubernetes集群中的节点信息
		nodes, err = h.getNodePerformanceProfiles()
		if err != nil {
			return nil, fmt.Errorf("获取节点性能信息失败: %v", err)
		}
	}

	// 执行调度算法
	debugFile4, _ := os.Create("/tmp/debug_dag_api.txt")
	if debugFile4 != nil {
		debugFile4.WriteString(fmt.Sprintf("dag_api.go: 算法='%s', 任务数=%d, 节点数=%d\n", algorithm, len(tasks), len(nodes)))
		debugFile4.Close()
	}
	scheduler := NewDAGScheduler(nodes, algorithm)
	scheduleResult, err := scheduler.ScheduleDAG(tasks)
	if err != nil {
		return nil, fmt.Errorf("执行调度算法失败: %v", err)
	}

	// 生成甘特图数据
	ganttChart := h.ganttGenerator.GenerateGanttChart(scheduleResult, nodes)

	// 创建Kubernetes Pods
	err = h.createKubernetesPods(tasks, scheduleResult)
	if err != nil {
		log.Printf("创建Kubernetes Pods失败: %v", err)
		// 不中断流程，仅记录警告
	}

	return &DAGUploadResponse{
		Success:        true,
		TaskGraph:      tasks,
		ScheduleResult: scheduleResult,
		GanttChart:     ganttChart,
		Timestamp:      time.Now(),
	}, nil
}

// getNodePerformanceProfiles 获取节点性能配置
func (h *DAGAPIHandler) getNodePerformanceProfiles() ([]NodePerformanceProfile, error) {
	// 从Kubernetes API获取节点列表
	nodeList, err := h.k8sClient.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		// 如果无法连接到Kubernetes，返回默认节点配置
		log.Printf("无法获取Kubernetes节点列表，使用默认配置: %v", err)
		return h.getDefaultNodeProfiles(), nil
	}

	nodes := make([]NodePerformanceProfile, len(nodeList.Items))
	for i, node := range nodeList.Items {
		// 从节点标签和注解中提取性能信息
		computePower := h.getNodeComputePower(&node)
		networkLatency := h.getNodeNetworkLatency(&node)
		networkBandwidth := h.getNodeNetworkBandwidth(&node)

		// 获取节点容量
		cpuCapacity := node.Status.Capacity.Cpu().MilliValue()
		memoryCapacity := node.Status.Capacity.Memory().Value() / (1024 * 1024) // 转换为MB

		// 尝试从annotations中获取网络矩阵和节点索引
		var networkMatrix [][]float64
		var nodeIndex int

		if matrixStr, exists := node.Annotations["dag-scheduler/network-matrix"]; exists {
			var matrix [][]float64
			if err := json.Unmarshal([]byte(matrixStr), &matrix); err == nil {
				networkMatrix = matrix
			}
		}

		if indexStr, exists := node.Annotations["dag-scheduler/node-index"]; exists {
			if idx, err := strconv.Atoi(indexStr); err == nil {
				nodeIndex = idx
			}
		}

		nodes[i] = NodePerformanceProfile{
			NodeID:           node.Name,
			ComputePower:     computePower,
			NetworkLatency:   networkLatency,
			NetworkBandwidth: networkBandwidth,
			CPUCapacity:      cpuCapacity,
			MemoryCapacity:   memoryCapacity,
			NetworkMatrix:    networkMatrix,
			NodeIndex:        nodeIndex,
		}
	}

	return nodes, nil
}

// getDefaultNodeProfiles 获取默认节点配置
func (h *DAGAPIHandler) getDefaultNodeProfiles() []NodePerformanceProfile {
	return []NodePerformanceProfile{
		{
			NodeID:           "node-1",
			ComputePower:     1.0,
			NetworkLatency:   10.0,
			NetworkBandwidth: 1000.0,
			CPUCapacity:      4000, // 4 cores
			MemoryCapacity:   8192, // 8GB
		},
		{
			NodeID:           "node-2",
			ComputePower:     1.5,
			NetworkLatency:   8.0,
			NetworkBandwidth: 1000.0,
			CPUCapacity:      8000,  // 8 cores
			MemoryCapacity:   16384, // 16GB
		},
		{
			NodeID:           "node-3",
			ComputePower:     0.8,
			NetworkLatency:   15.0,
			NetworkBandwidth: 500.0,
			CPUCapacity:      2000, // 2 cores
			MemoryCapacity:   4096, // 4GB
		},
	}
}

// 辅助函数：从节点中提取性能信息
func (h *DAGAPIHandler) getNodeComputePower(node interface{}) float64 {
	// 从节点标签或注解中提取计算能力，默认为1.0
	return 1.0
}

func (h *DAGAPIHandler) getNodeNetworkLatency(node interface{}) float64 {
	// 从节点标签或注解中提取网络延迟，默认为10ms
	return 10.0
}

func (h *DAGAPIHandler) getNodeNetworkBandwidth(node interface{}) float64 {
	// 从节点标签或注解中提取网络带宽，默认为1000MB/s
	return 1000.0
}

// parseClusterConfig 解析集群配置文件
func (h *DAGAPIHandler) parseClusterConfig(configContent []byte) ([]NodePerformanceProfile, error) {
	var clusterConfig ClusterConfig
	err := json.Unmarshal(configContent, &clusterConfig)
	if err != nil {
		return nil, fmt.Errorf("解析集群配置JSON失败: %v", err)
	}

	// 验证网络矩阵维度
	nodeCount := len(clusterConfig.Nodes)
	if len(clusterConfig.NetworkMatrix.Matrix) != nodeCount {
		return nil, fmt.Errorf("网络矩阵行数(%d)与节点数量(%d)不匹配",
			len(clusterConfig.NetworkMatrix.Matrix), nodeCount)
	}

	for i, row := range clusterConfig.NetworkMatrix.Matrix {
		if len(row) != nodeCount {
			return nil, fmt.Errorf("网络矩阵第%d行列数(%d)与节点数量(%d)不匹配",
				i, len(row), nodeCount)
		}
	}

	// 转换为NodePerformanceProfile
	nodes := make([]NodePerformanceProfile, nodeCount)
	for i, node := range clusterConfig.Nodes {
		// 使用配置文件中的网络带宽，如果未设置则使用默认值
		networkBandwidth := node.NetworkBandwidth
		if networkBandwidth == 0 {
			networkBandwidth = 100.0 // 默认带宽100MB/s
		}

		nodes[i] = NodePerformanceProfile{
			NodeID:           node.NodeID,
			ComputePower:     node.ComputePower,
			NetworkLatency:   node.NetworkLatency,
			NetworkBandwidth: networkBandwidth, // 使用配置文件中的实际值
			CPUCapacity:      node.CPUCapacity,
			MemoryCapacity:   node.MemoryCapacity,
			GPUCapacity:      node.GPUCapacity,
			NetworkMatrix:    clusterConfig.NetworkMatrix.Matrix, // 存储完整的网络矩阵
			NodeIndex:        i,                                  // 存储节点在矩阵中的索引
		}
	}

	return nodes, nil
}

// createKubernetesPods 创建Kubernetes Pods
func (h *DAGAPIHandler) createKubernetesPods(tasks []DAGTask, scheduleResult *DAGScheduleResult) error {
	// 为每个调度结果创建Pod
	for _, schedule := range scheduleResult.Tasks {
		// 找到对应的任务
		var task *DAGTask
		for i := range tasks {
			if tasks[i].TaskID == schedule.TaskID {
				task = &tasks[i]
				break
			}
		}

		if task == nil {
			continue
		}

		// 创建Pod定义
		err := h.createPodForTask(task, &schedule)
		if err != nil {
			log.Printf("创建Pod失败 (TaskID: %d): %v", task.TaskID, err)
		}
	}

	return nil
}

// createPodForTask 为任务创建Pod
func (h *DAGAPIHandler) createPodForTask(task *DAGTask, schedule *DAGTaskSchedule) error {
	// 这里可以实现Pod创建逻辑
	// 暂时只记录日志
	log.Printf("创建Pod: TaskID=%d, Node=%s, Image=%s",
		task.TaskID, schedule.NodeName, task.DockerImage)
	return nil
}

// sendErrorResponse 发送错误响应
func (h *DAGAPIHandler) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.WriteHeader(statusCode)
	response := DAGUploadResponse{
		Success:   false,
		Error:     message,
		Timestamp: time.Now(),
	}
	json.NewEncoder(w).Encode(response)
}

// RegisterRoutes 注册路由
func (h *DAGAPIHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/dag/upload", h.HandleDAGUpload)
	mux.HandleFunc("/api/dag/samples", h.HandleSampleFiles)
	mux.HandleFunc("/api/dag/history", h.HandleSchedulingHistory)
	mux.HandleFunc("/api/dag/nodes", h.HandleNodePerformance)
}

// StartServer 启动HTTP服务器
func StartDAGServer(port int) error {
	handler, err := NewDAGAPIHandler()
	if err != nil {
		return fmt.Errorf("创建API处理器失败: %v", err)
	}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// 添加健康检查端点
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	addr := ":" + strconv.Itoa(port)
	log.Printf("DAG调度服务器启动在端口 %d", port)

	return http.ListenAndServe(addr, mux)
}
