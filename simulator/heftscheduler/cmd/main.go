package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog/v2"

	"sigs.k8s.io/kube-scheduler-simulator/simulator/heftscheduler/pkg"
)

// HEFTSchedulerServer HEFT调度器服务器
type HEFTSchedulerServer struct {
	service   *pkg.HEFTSchedulerService
	config    *pkg.HEFTSchedulerConfig
	k8sClient kubernetes.Interface
}

func main() {
	fmt.Printf("🚨🚨🚨 MAIN FUNCTION STARTED 🚨🚨🚨\n")

	// 命令行参数
	var (
		kubeconfig         = flag.String("kubeconfig", "", "path to kubeconfig file")
		port               = flag.Int("port", 8080, "server port")
		schedulingInterval = flag.Duration("scheduling-interval", 30*time.Second, "scheduling interval")
		maxBatchSize       = flag.Int("max-batch-size", 50, "maximum batch size for scheduling")
		enableTwoStage     = flag.Bool("enable-two-stage", true, "enable two-stage HEFT scheduling")
	)
	flag.Parse()

	fmt.Printf("🚨🚨🚨 FLAGS PARSED, PORT=%d 🚨🚨🚨\n", *port)

	klog.InitFlags(nil)
	defer klog.Flush()

	klog.InfoS("PPCFT_DEBUG_MARKER_MAIN_FUNCTION_STARTED: main函数开始执行，klog已初始化")

	// 创建Kubernetes客户端
	client, err := createKubernetesClient(*kubeconfig)
	if err != nil {
		klog.Fatalf("创建Kubernetes客户端失败: %v", err)
	}

	// 创建HEFT调度器配置
	config := &pkg.HEFTSchedulerConfig{
		EnableTwoStageScheduling: *enableTwoStage,
		SchedulingInterval:       *schedulingInterval,
		MaxBatchSize:             *maxBatchSize,
		ConsiderDependencies:     true,
		NetworkTopologyWeight:    0.3,
		LoadBalanceWeight:        0.2,
	}

	// 创建HEFT调度器服务
	service := pkg.NewHEFTSchedulerService(client, config)

	// 创建HTTP服务器
	server := &HEFTSchedulerServer{
		service:   service,
		config:    config,
		k8sClient: client,
	}

	// 启动定期调度任务
	go server.startSchedulingLoop()

	// 启动HTTP服务器
	server.startHTTPServer(*port)
}

// createKubernetesClient 创建Kubernetes客户端
func createKubernetesClient(kubeconfig string) (kubernetes.Interface, error) {
	var config *rest.Config
	var err error

	if kubeconfig != "" {
		// 使用指定的kubeconfig文件
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	} else {
		// 尝试使用环境变量配置的API服务器
		apiServerURL := os.Getenv("KUBE_API_SERVER_URL")
		if apiServerURL != "" {
			config = &rest.Config{
				Host: apiServerURL,
			}
		} else {
			// 使用集群内配置
			config, err = rest.InClusterConfig()
		}
	}

	if err != nil {
		return nil, err
	}

	return kubernetes.NewForConfig(config)
}

// startSchedulingLoop 启动调度循环
func (s *HEFTSchedulerServer) startSchedulingLoop() {
	klog.InfoS("启动HEFT调度循环", "间隔", s.config.SchedulingInterval)

	ticker := time.NewTicker(s.config.SchedulingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.performScheduling()
		}
	}
}

// performScheduling 执行调度
func (s *HEFTSchedulerServer) performScheduling() {
	ctx := context.Background()

	klog.V(2).InfoS("开始执行HEFT调度")

	// 处理待调度的Pods
	response, err := s.service.ProcessPendingPods(ctx)
	if err != nil {
		klog.ErrorS(err, "处理待调度Pods失败")
		return
	}

	if len(response.Decisions) == 0 {
		klog.V(3).InfoS("没有调度决策需要执行")
		return
	}

	// 应用调度决策
	err = s.service.ApplySchedulingDecisions(ctx, response.Decisions)
	if err != nil {
		klog.ErrorS(err, "应用调度决策失败")
		return
	}

	klog.InfoS("HEFT调度执行完成",
		"调度决策数", len(response.Decisions),
		"总完成时间", response.Result.Makespan,
		"效率", response.Result.Efficiency)
}

// startHTTPServer 启动HTTP服务器
func (s *HEFTSchedulerServer) startHTTPServer(port int) {
	e := echo.New()

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// 路由
	e.GET("/health", s.healthCheck)
	e.GET("/status", s.getStatus)
	e.POST("/schedule", s.manualSchedule)
	e.GET("/metrics", s.getMetrics)

	// DAG调度API路由
	s.registerDAGRoutes(e)

	// 启动服务器
	address := fmt.Sprintf(":%d", port)
	klog.InfoS("启动HEFT调度器HTTP服务器", "地址", address)
	fmt.Printf("=== [DEBUG] Echo服务器启动在端口 %d ===\n", port)
	klog.InfoS("DEBUG: Echo服务器启动", "端口", port)

	// 优雅关闭
	go func() {
		fmt.Printf("🚨🚨🚨 ECHO SERVER STARTING ON %s 🚨🚨🚨\n", address)
		klog.InfoS("ECHO_SERVER_STARTING", "地址", address)
		if err := e.Start(address); err != nil && err != http.ErrServerClosed {
			fmt.Printf("🚨🚨🚨 ECHO SERVER START FAILED: %v 🚨🚨🚨\n", err)
			klog.Fatalf("HTTP服务器启动失败: %v", err)
		}
		fmt.Printf("🚨🚨🚨 ECHO SERVER STARTED SUCCESSFULLY 🚨🚨🚨\n")
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	klog.InfoS("关闭HEFT调度器服务器")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		klog.ErrorS(err, "服务器关闭失败")
	}
}

// healthCheck 健康检查
func (s *HEFTSchedulerServer) healthCheck(c echo.Context) error {
	fmt.Printf("🚨🚨🚨 ECHO HEALTH CHECK CALLED 🚨🚨🚨\n")
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ECHO_SERVER_WORKING",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// getStatus 获取调度器状态
func (s *HEFTSchedulerServer) getStatus(c echo.Context) error {
	status := map[string]interface{}{
		"enabled":            s.config.EnableTwoStageScheduling,
		"schedulingInterval": s.config.SchedulingInterval.String(),
		"maxBatchSize":       s.config.MaxBatchSize,
		"lastSchedule":       time.Now().Format(time.RFC3339),
	}

	return c.JSON(http.StatusOK, status)
}

// manualSchedule 手动触发调度
func (s *HEFTSchedulerServer) manualSchedule(c echo.Context) error {
	ctx := c.Request().Context()

	klog.InfoS("收到手动调度请求")

	// 处理待调度的Pods
	response, err := s.service.ProcessPendingPods(ctx)
	if err != nil {
		klog.ErrorS(err, "手动调度失败")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	// 应用调度决策
	if len(response.Decisions) > 0 {
		err = s.service.ApplySchedulingDecisions(ctx, response.Decisions)
		if err != nil {
			klog.ErrorS(err, "应用调度决策失败")
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, response)
}

// getMetrics 获取调度指标
func (s *HEFTSchedulerServer) getMetrics(c echo.Context) error {
	// 这里可以集成Prometheus指标
	metrics := map[string]interface{}{
		"total_schedules":      0, // 总调度次数
		"successful_schedules": 0, // 成功调度次数
		"failed_schedules":     0, // 失败调度次数
		"average_makespan":     0, // 平均完成时间
		"average_efficiency":   0, // 平均效率
	}

	return c.JSON(http.StatusOK, metrics)
}

// registerDAGRoutes 注册DAG调度API路由
func (s *HEFTSchedulerServer) registerDAGRoutes(e *echo.Echo) {
	// DAG调度API组
	dag := e.Group("/api/dag")

	// 添加测试路由
	dag.GET("/test", func(c echo.Context) error {
		fmt.Printf("🚨🚨🚨 TEST ROUTE CALLED 🚨🚨🚨\n")
		return c.JSON(200, map[string]string{"status": "test route works"})
	})

	// 文件上传和调度
	dag.POST("/upload", s.handleDAGUpload)
	fmt.Printf("=== [DEBUG] 注册路由: POST /api/dag/upload ===\n")
	klog.InfoS("DEBUG: 注册路由", "路径", "POST /api/dag/upload")

	// 获取示例文件
	dag.GET("/samples", s.handleSampleFiles)

	// 获取节点性能信息
	dag.GET("/nodes", s.handleNodePerformance)

	// 获取调度历史
	dag.GET("/history", s.handleSchedulingHistory)

	klog.InfoS("DAG调度API路由已注册", "前缀", "/api/dag")
}

// handleDAGUpload 处理DAG文件上传和调度
func (s *HEFTSchedulerServer) handleDAGUpload(c echo.Context) error {
	// 调试：记录请求到达
	debugFile3, _ := os.Create("/tmp/debug_request.txt")
	if debugFile3 != nil {
		debugFile3.WriteString("Echo handleDAGUpload被调用\n")
		debugFile3.Close()
	}
	fmt.Printf("=== [DEBUG] Echo handleDAGUpload 被调用 ===\n")
	// 读取依赖矩阵文件
	depFile, err := c.FormFile("dependencyMatrix")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("读取依赖矩阵文件失败: %v", err),
		})
	}

	// 读取性能矩阵文件
	perfFile, err := c.FormFile("performanceMatrix")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("读取性能矩阵文件失败: %v", err),
		})
	}

	// 读取文件内容
	depContent, err := readUploadedFile(depFile)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("读取依赖矩阵文件内容失败: %v", err),
		})
	}

	perfContent, err := readUploadedFile(perfFile)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("读取性能矩阵文件内容失败: %v", err),
		})
	}

	// 获取调度算法参数
	algorithm := c.FormValue("algorithm")
	if algorithm == "" {
		algorithm = "heft"
	}

	// 读取集群配置文件（可选）
	var clusterConfigContent []byte
	clusterConfigFile, err := c.FormFile("clusterConfig")
	if err == nil {
		clusterConfigContent, err = readUploadedFileBytes(clusterConfigFile)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": fmt.Sprintf("读取集群配置文件内容失败: %v", err),
			})
		}
	}

	// 处理DAG调度
	response, err := s.processDAGScheduling(depContent, perfContent, algorithm, clusterConfigContent)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("DAG调度失败: %v", err),
		})
	}

	return c.JSON(http.StatusOK, response)
}

// handleSampleFiles 提供示例文件
func (s *HEFTSchedulerServer) handleSampleFiles(c echo.Context) error {
	fileType := c.QueryParam("type")

	parser := pkg.NewMatrixParser()

	var content string
	switch fileType {
	case "dependency":
		content = parser.GenerateSampleDependencyMatrix()
	case "performance":
		content = parser.GenerateSamplePerformanceMatrix()
	default:
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "未知的文件类型",
		})
	}

	response := map[string]interface{}{
		"success": true,
		"content": content,
		"type":    fileType,
	}

	return c.JSON(http.StatusOK, response)
}

// handleNodePerformance 获取节点性能信息
func (s *HEFTSchedulerServer) handleNodePerformance(c echo.Context) error {
	// 从Kubernetes获取节点信息
	nodes, err := s.getNodePerformanceProfiles()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("获取节点信息失败: %v", err),
		})
	}

	response := map[string]interface{}{
		"success": true,
		"nodes":   nodes,
	}

	return c.JSON(http.StatusOK, response)
}

// handleSchedulingHistory 获取调度历史
func (s *HEFTSchedulerServer) handleSchedulingHistory(c echo.Context) error {
	// 这里可以实现调度历史的存储和检索
	// 暂时返回空列表
	response := map[string]interface{}{
		"success": true,
		"history": []interface{}{},
	}

	return c.JSON(http.StatusOK, response)
}

// 辅助函数

// readUploadedFile 读取上传文件内容
func readUploadedFile(fileHeader *multipart.FileHeader) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// readUploadedFileBytes 读取上传文件内容为字节数组
func readUploadedFileBytes(file *multipart.FileHeader) ([]byte, error) {
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	content, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}

	return content, nil
}

// processDAGScheduling 处理DAG调度
func (s *HEFTSchedulerServer) processDAGScheduling(depMatrixContent, perfMatrixContent, algorithm string, clusterConfigContent []byte) (*pkg.DAGUploadResponse, error) {
	parser := pkg.NewMatrixParser()

	// 解析矩阵文件
	depMatrix, err := parser.ParseDependencyMatrix(depMatrixContent)
	if err != nil {
		return nil, fmt.Errorf("解析依赖矩阵失败: %v", err)
	}

	perfMatrix, err := parser.ParsePerformanceMatrix(perfMatrixContent)
	if err != nil {
		return nil, fmt.Errorf("解析性能矩阵失败: %v", err)
	}

	// 构建DAG任务图
	tasks, err := parser.BuildDAGTasks(depMatrix, perfMatrix)
	if err != nil {
		return nil, fmt.Errorf("构建DAG任务图失败: %v", err)
	}

	// 验证DAG
	err = parser.ValidateDAG(tasks)
	if err != nil {
		return nil, fmt.Errorf("DAG验证失败: %v", err)
	}

	// 获取节点性能信息
	var nodes []pkg.NodePerformanceProfile
	if len(clusterConfigContent) > 0 {
		// 使用上传的集群配置
		nodes, err = s.parseClusterConfig(clusterConfigContent)
		if err != nil {
			return nil, fmt.Errorf("解析集群配置失败: %v", err)
		}
	} else {
		// 从Kubernetes API获取或使用默认配置
		nodes, err = s.getNodePerformanceProfiles()
		if err != nil {
			return nil, fmt.Errorf("获取节点性能信息失败: %v", err)
		}
	}

	// 执行调度算法
	debugFile2, _ := os.Create("/tmp/debug_main.txt")
	if debugFile2 != nil {
		debugFile2.WriteString(fmt.Sprintf("main.go: 算法='%s', 任务数=%d, 节点数=%d\n", algorithm, len(tasks), len(nodes)))
		debugFile2.Close()
	}
	scheduler := pkg.NewDAGScheduler(nodes, algorithm)
	scheduleResult, err := scheduler.ScheduleDAG(tasks)
	if err != nil {
		return nil, fmt.Errorf("执行调度算法失败: %v", err)
	}

	// 生成甘特图数据
	ganttGenerator := pkg.NewGanttGenerator()
	ganttChart := ganttGenerator.GenerateGanttChart(scheduleResult, nodes)

	// 创建Kubernetes Pods（可选）
	err = s.createKubernetesPods(tasks, scheduleResult)
	if err != nil {
		klog.Warningf("创建Kubernetes Pods失败: %v", err)
		// 不中断流程，仅记录警告
	}

	// 处理JSON序列化问题：将+Inf值转换为大数值
	sanitizedTasks := sanitizeTasksForJSON(tasks)

	return &pkg.DAGUploadResponse{
		Success:        true,
		TaskGraph:      sanitizedTasks,
		ScheduleResult: scheduleResult,
		GanttChart:     ganttChart,
		Timestamp:      time.Now(),
	}, nil
}

// getNodePerformanceProfiles 获取节点性能配置
func (s *HEFTSchedulerServer) getNodePerformanceProfiles() ([]pkg.NodePerformanceProfile, error) {
	// 从Kubernetes API获取节点列表
	nodeList, err := s.k8sClient.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		// 如果无法连接到Kubernetes，返回默认节点配置
		klog.Warningf("无法获取Kubernetes节点列表，使用默认配置: %v", err)
		return s.getDefaultNodeProfiles(), nil
	}

	nodes := make([]pkg.NodePerformanceProfile, len(nodeList.Items))
	for i, node := range nodeList.Items {
		// 从节点标签和注解中提取性能信息
		computePower := s.getNodeComputePower(&node)
		networkLatency := s.getNodeNetworkLatency(&node)
		networkBandwidth := s.getNodeNetworkBandwidth(&node)

		// 获取节点容量
		cpuCapacity := node.Status.Capacity.Cpu().MilliValue()
		memoryCapacity := node.Status.Capacity.Memory().Value() / (1024 * 1024) // 转换为MB

		nodes[i] = pkg.NodePerformanceProfile{
			NodeID:           node.Name,
			ComputePower:     computePower,
			NetworkLatency:   networkLatency,
			NetworkBandwidth: networkBandwidth,
			CPUCapacity:      cpuCapacity,
			MemoryCapacity:   memoryCapacity,
		}
	}

	return nodes, nil
}

// parseClusterConfig 解析集群配置文件
func (s *HEFTSchedulerServer) parseClusterConfig(configContent []byte) ([]pkg.NodePerformanceProfile, error) {
	var clusterConfig pkg.ClusterConfig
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
	nodes := make([]pkg.NodePerformanceProfile, nodeCount)
	for i, node := range clusterConfig.Nodes {
		nodes[i] = pkg.NodePerformanceProfile{
			NodeID:           node.NodeID,
			ComputePower:     node.ComputePower,
			NetworkLatency:   node.NetworkLatency,
			NetworkBandwidth: node.NetworkBandwidth, // 使用配置文件中的带宽值
			CPUCapacity:      node.CPUCapacity,
			MemoryCapacity:   node.MemoryCapacity,
			GPUCapacity:      node.GPUCapacity,
			NetworkMatrix:    clusterConfig.NetworkMatrix.Matrix, // 存储完整的网络矩阵
			NodeIndex:        i,                                  // 存储节点在矩阵中的索引
		}
	}

	return nodes, nil
}

// getDefaultNodeProfiles 获取默认节点配置
func (s *HEFTSchedulerServer) getDefaultNodeProfiles() []pkg.NodePerformanceProfile {
	return []pkg.NodePerformanceProfile{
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

// 从节点中提取性能信息的辅助函数
func (s *HEFTSchedulerServer) getNodeComputePower(node interface{}) float64 {
	// 从节点标签或注解中提取计算能力，默认为1.0
	return 1.0
}

func (s *HEFTSchedulerServer) getNodeNetworkLatency(node interface{}) float64 {
	// 从节点标签或注解中提取网络延迟，默认为10ms
	return 10.0
}

func (s *HEFTSchedulerServer) getNodeNetworkBandwidth(node interface{}) float64 {
	// 从节点标签或注解中提取网络带宽，默认为1000MB/s
	return 1000.0
}

// createKubernetesPods 创建Kubernetes Pods
func (s *HEFTSchedulerServer) createKubernetesPods(tasks []pkg.DAGTask, scheduleResult *pkg.DAGScheduleResult) error {
	// 为每个调度结果创建Pod
	for _, schedule := range scheduleResult.Tasks {
		// 找到对应的任务
		var task *pkg.DAGTask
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
		err := s.createPodForTask(task, &schedule)
		if err != nil {
			klog.Warningf("创建Pod失败 (TaskID: %d): %v", task.TaskID, err)
		}
	}

	return nil
}

// createPodForTask 为任务创建Pod
func (s *HEFTSchedulerServer) createPodForTask(task *pkg.DAGTask, schedule *pkg.DAGTaskSchedule) error {
	// 这里可以实现Pod创建逻辑
	// 暂时只记录日志
	klog.Infof("创建Pod: TaskID=%d, Node=%s, Image=%s",
		task.TaskID, schedule.NodeName, task.DockerImage)
	return nil
}

// sanitizeTasksForJSON 处理任务中的+Inf值，将其转换为JSON可序列化的大数值
func sanitizeTasksForJSON(tasks []pkg.DAGTask) []pkg.DAGTask {
	const maxFloat = 1e9 // 用一个大数值代替+Inf

	sanitizedTasks := make([]pkg.DAGTask, len(tasks))
	for i, task := range tasks {
		sanitizedTasks[i] = task

		// 处理CPM矩阵中的+Inf值
		if len(task.CPM) > 0 {
			sanitizedTasks[i].CPM = make([]float64, len(task.CPM))
			for j, value := range task.CPM {
				if math.IsInf(value, 1) { // 正无穷大
					sanitizedTasks[i].CPM[j] = maxFloat
				} else {
					sanitizedTasks[i].CPM[j] = value
				}
			}
		}

		// 处理HCPM矩阵中的+Inf值
		if len(task.HCPM) > 0 {
			sanitizedTasks[i].HCPM = make([]float64, len(task.HCPM))
			for j, value := range task.HCPM {
				if math.IsInf(value, 1) { // 正无穷大
					sanitizedTasks[i].HCPM[j] = maxFloat
				} else {
					sanitizedTasks[i].HCPM[j] = value
				}
			}
		}

		// 处理CCM矩阵中的+Inf值
		if len(task.CCM) > 0 {
			sanitizedTasks[i].CCM = make([]float64, len(task.CCM))
			for j, value := range task.CCM {
				if math.IsInf(value, 1) { // 正无穷大
					sanitizedTasks[i].CCM[j] = maxFloat
				} else {
					sanitizedTasks[i].CCM[j] = value
				}
			}
		}

		// 处理OptimisticCostTable中的+Inf值 (PEFT算法)
		if len(task.OptimisticCostTable) > 0 {
			sanitizedTasks[i].OptimisticCostTable = make([]float64, len(task.OptimisticCostTable))
			for j, value := range task.OptimisticCostTable {
				if math.IsInf(value, 1) { // 正无穷大
					sanitizedTasks[i].OptimisticCostTable[j] = maxFloat
				} else {
					sanitizedTasks[i].OptimisticCostTable[j] = value
				}
			}
		}
	}

	return sanitizedTasks
}
