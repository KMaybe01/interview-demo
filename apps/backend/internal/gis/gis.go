package gis

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPointCount = 100000
	maxPointCount     = 200000
)

type Point struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Value float64 `json:"value"`
}

// GetGISPoints  godoc
// @Summary     GIS 地理坐标数据
// @Description 生成北京中心经纬度周围的模拟 GIS 点数据（含螺旋分布），用于前端地图可视化
// @Tags        演示
// @Produce     json
// @Security    Bearer
// @Param       count query int false "点数 (1-500000)" default(100000)
// @Success     200 {object} map[string]interface{}
// @Router      /gis/points [get]
func GISPoints(c *gin.Context) {
	countStr := c.DefaultQuery("count", strconv.Itoa(defaultPointCount))
	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 || count > maxPointCount {
		count = defaultPointCount
	}

	// 逐点编码写出，避免一次性构造/序列化 50 万点的切片造成内存峰值。
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Status(http.StatusOK)
	encoder := json.NewEncoder(c.Writer)
	_, _ = io.WriteString(c.Writer, `{"count":`+strconv.Itoa(count)+`,"points":[`)
	for i := 0; i < count; i++ {
		if i > 0 {
			_, _ = io.WriteString(c.Writer, ",")
		}
		if err := encoder.Encode(pointAt(i, count)); err != nil {
			return
		}
	}
	_, _ = io.WriteString(c.Writer, `]}`)
}

func pointAt(i, count int) Point {
	angle := float64(i) * 2 * math.Pi / float64(count)
	radius := 0.01 + float64(i)*0.00001
	return Point{
		X:     116.397128 + radius*math.Cos(angle),
		Y:     39.916527 + radius*math.Sin(angle),
		Value: float64(i) / float64(count),
	}
}

func generatePoints(count int) []Point {
	points := make([]Point, count)
	for i := 0; i < count; i++ {
		points[i] = pointAt(i, count)
	}
	return points
}
