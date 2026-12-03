// 文件功能：验证服务端口归一化和监控端口选择规则。
package domain

import (
	"reflect"
	"testing"
)

// TestNormalizePorts 验证端口过滤、去重和排序。
func TestNormalizePorts(t *testing.T) {
	got := NormalizePorts([]int{2182, 2181, 2182, 0, -1})
	want := []int{2181, 2182}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizePorts() = %v, want %v", got, want)
	}
}

// TestSelectMonitorPort 验证特殊服务端口范围及默认首端口规则。
func TestSelectMonitorPort(t *testing.T) {
	tests := []struct {
		service string
		ports   []int
		want    int
	}{
		{service: "codis-proxy", ports: []int{19004, 19002, 18080}, want: 19004},
		{service: "beam.smp", ports: []int{15691, 15672}, want: 15691},
		{service: "kafka", ports: []int{19092, 9093}, want: 19092},
		{service: "zookeeper", ports: []int{2182, 2181}, want: 2182},
		{service: "nacos", ports: []int{8849, 8848}, want: 8849},
		{service: "canal-server", ports: []int{11111, 11112}, want: 11112},
		{service: "mysqld", ports: []int{3307, 3306}, want: 3306},
	}
	for _, test := range tests {
		got, err := SelectMonitorPort(test.service, test.ports)
		if err != nil {
			t.Errorf("SelectMonitorPort(%q): %v", test.service, err)
			continue
		}
		if got != test.want {
			t.Errorf("SelectMonitorPort(%q) = %d, want %d", test.service, got, test.want)
		}
	}
}

// TestSelectMonitorPortRejectsMissingSpecialPort 验证范围服务缺少匹配端口时明确失败。
func TestSelectMonitorPortRejectsMissingSpecialPort(t *testing.T) {
	if _, err := SelectMonitorPort("kafka", []int{3306}); err == nil {
		t.Fatal("expected error for Kafka without a configured monitor port")
	}
}
