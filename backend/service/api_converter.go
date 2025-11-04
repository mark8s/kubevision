package service

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"regexp"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	k8syaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/yaml"
)

// APIConverter 处理 Kubernetes API 版本转换
type APIConverter struct {
	conversions map[string]APIConversion
}

// APIConversion 定义 API 版本转换规则
type APIConversion struct {
	OldAPIVersion string
	NewAPIVersion string
	Kind          string
	FieldChanges  map[string]string // 字段名称变更映射
}

// NewAPIConverter 创建 API 转换器
func NewAPIConverter() *APIConverter {
	return &APIConverter{
		conversions: map[string]APIConversion{
			// Deployment 转换
			"extensions/v1beta1.Deployment": {
				OldAPIVersion: "extensions/v1beta1",
				NewAPIVersion: "apps/v1",
				Kind:          "Deployment",
				FieldChanges:  map[string]string{},
			},
			"apps/v1beta1.Deployment": {
				OldAPIVersion: "apps/v1beta1",
				NewAPIVersion: "apps/v1",
				Kind:          "Deployment",
				FieldChanges:  map[string]string{},
			},
			"apps/v1beta2.Deployment": {
				OldAPIVersion: "apps/v1beta2",
				NewAPIVersion: "apps/v1",
				Kind:          "Deployment",
				FieldChanges:  map[string]string{},
			},
			// DaemonSet 转换
			"extensions/v1beta1.DaemonSet": {
				OldAPIVersion: "extensions/v1beta1",
				NewAPIVersion: "apps/v1",
				Kind:          "DaemonSet",
				FieldChanges:  map[string]string{},
			},
			"apps/v1beta2.DaemonSet": {
				OldAPIVersion: "apps/v1beta2",
				NewAPIVersion: "apps/v1",
				Kind:          "DaemonSet",
				FieldChanges:  map[string]string{},
			},
			// ReplicaSet 转换
			"extensions/v1beta1.ReplicaSet": {
				OldAPIVersion: "extensions/v1beta1",
				NewAPIVersion: "apps/v1",
				Kind:          "ReplicaSet",
				FieldChanges:  map[string]string{},
			},
			"apps/v1beta2.ReplicaSet": {
				OldAPIVersion: "apps/v1beta2",
				NewAPIVersion: "apps/v1",
				Kind:          "ReplicaSet",
				FieldChanges:  map[string]string{},
			},
			// StatefulSet 转换
			"apps/v1beta1.StatefulSet": {
				OldAPIVersion: "apps/v1beta1",
				NewAPIVersion: "apps/v1",
				Kind:          "StatefulSet",
				FieldChanges:  map[string]string{},
			},
			"apps/v1beta2.StatefulSet": {
				OldAPIVersion: "apps/v1beta2",
				NewAPIVersion: "apps/v1",
				Kind:          "StatefulSet",
				FieldChanges:  map[string]string{},
			},
			// NetworkPolicy 转换
			"extensions/v1beta1.NetworkPolicy": {
				OldAPIVersion: "extensions/v1beta1",
				NewAPIVersion: "networking.k8s.io/v1",
				Kind:          "NetworkPolicy",
				FieldChanges:  map[string]string{},
			},
			// Ingress 转换
			"extensions/v1beta1.Ingress": {
				OldAPIVersion: "extensions/v1beta1",
				NewAPIVersion: "networking.k8s.io/v1",
				Kind:          "Ingress",
				FieldChanges:  map[string]string{},
			},
			"networking.k8s.io/v1beta1.Ingress": {
				OldAPIVersion: "networking.k8s.io/v1beta1",
				NewAPIVersion: "networking.k8s.io/v1",
				Kind:          "Ingress",
				FieldChanges:  map[string]string{},
			},
			// PodSecurityPolicy 转换 (已废弃，但可以尝试转换)
			"extensions/v1beta1.PodSecurityPolicy": {
				OldAPIVersion: "extensions/v1beta1",
				NewAPIVersion: "policy/v1beta1",
				Kind:          "PodSecurityPolicy",
				FieldChanges:  map[string]string{},
			},
		},
	}
}

// ConvertManifest 转换整个 manifest 文件（可能包含多个资源）
func (c *APIConverter) ConvertManifest(manifest string) (string, error) {
	if manifest == "" {
		return "", nil
	}

	// 分割多个 YAML 文档
	docs := strings.Split(manifest, "\n---\n")
	var convertedDocs []string

	for _, doc := range docs {
		doc = strings.TrimSpace(doc)
		if doc == "" {
			continue
		}

		converted, err := c.convertSingleResource(doc)
		if err != nil {
			log.Printf("⚠️  转换资源时出错: %v, 使用原始内容", err)
			convertedDocs = append(convertedDocs, doc)
		} else {
			convertedDocs = append(convertedDocs, converted)
		}
	}

	return strings.Join(convertedDocs, "\n---\n"), nil
}

// convertSingleResource 转换单个 Kubernetes 资源
func (c *APIConverter) convertSingleResource(resourceYAML string) (string, error) {
	// 解析 YAML 为 unstructured 对象
	obj := &unstructured.Unstructured{}
	decoder := k8syaml.NewYAMLOrJSONDecoder(bytes.NewReader([]byte(resourceYAML)), 4096)
	if err := decoder.Decode(obj); err != nil {
		if err == io.EOF {
			return resourceYAML, nil
		}
		return "", fmt.Errorf("解析 YAML 失败: %w", err)
	}

	// 获取当前的 apiVersion 和 kind
	apiVersion := obj.GetAPIVersion()
	kind := obj.GetKind()

	if apiVersion == "" || kind == "" {
		// 可能是空对象或注释，返回原始内容
		return resourceYAML, nil
	}

	// 查找转换规则
	key := fmt.Sprintf("%s.%s", apiVersion, kind)
	conversion, exists := c.conversions[key]

	if !exists {
		// 无需转换，返回原始内容
		return resourceYAML, nil
	}

	log.Printf("🔄 转换 API 版本: %s/%s (%s → %s)", kind, obj.GetName(), conversion.OldAPIVersion, conversion.NewAPIVersion)

	// 执行转换
	obj.SetAPIVersion(conversion.NewAPIVersion)

	// 应用字段变更
	for oldField, newField := range conversion.FieldChanges {
		if value, found, err := unstructured.NestedFieldCopy(obj.Object, strings.Split(oldField, ".")...); err == nil && found {
			unstructured.SetNestedField(obj.Object, value, strings.Split(newField, ".")...)
			unstructured.RemoveNestedField(obj.Object, strings.Split(oldField, ".")...)
		}
	}

	// 特殊处理：确保 selector 字段存在（apps/v1 需要）
	if conversion.NewAPIVersion == "apps/v1" && (kind == "Deployment" || kind == "DaemonSet" || kind == "ReplicaSet" || kind == "StatefulSet") {
		c.ensureSelectorForAppsV1(obj, kind)
	}

	// 特殊处理：Ingress API 变更
	if kind == "Ingress" && conversion.NewAPIVersion == "networking.k8s.io/v1" {
		c.convertIngressToV1(obj)
	}

	// 将转换后的对象转回 YAML
	convertedYAML, err := yaml.Marshal(obj.Object)
	if err != nil {
		return "", fmt.Errorf("序列化转换后的对象失败: %w", err)
	}

	return string(convertedYAML), nil
}

// ensureSelectorForAppsV1 确保 apps/v1 资源有正确的 selector
func (c *APIConverter) ensureSelectorForAppsV1(obj *unstructured.Unstructured, kind string) {
	// 检查 spec.selector 是否存在
	selector, found, _ := unstructured.NestedMap(obj.Object, "spec", "selector")
	if found && selector != nil {
		// selector 已存在，检查是否有 matchLabels
		if matchLabels, exists := selector["matchLabels"]; exists && matchLabels != nil {
			return // matchLabels 已存在
		}
	}

	// 尝试从 spec.template.metadata.labels 获取标签
	templateLabels, found, _ := unstructured.NestedStringMap(obj.Object, "spec", "template", "metadata", "labels")
	if !found || len(templateLabels) == 0 {
		log.Printf("⚠️  无法为 %s 自动生成 selector，请手动检查", kind)
		return
	}

	// 将 map[string]string 转换为 map[string]interface{}
	matchLabels := make(map[string]interface{})
	for k, v := range templateLabels {
		matchLabels[k] = v
	}

	// 创建 matchLabels selector
	newSelector := map[string]interface{}{
		"matchLabels": matchLabels,
	}
	unstructured.SetNestedMap(obj.Object, newSelector, "spec", "selector")
	log.Printf("✅ 为 %s 自动添加 selector.matchLabels", kind)
}

// convertIngressToV1 转换 Ingress 到 networking.k8s.io/v1
func (c *APIConverter) convertIngressToV1(obj *unstructured.Unstructured) {
	// networking.k8s.io/v1 的 Ingress 有重大 API 变更
	// 主要变更：spec.backend → spec.defaultBackend
	//         rules[].http.paths[].backend.serviceName/servicePort → backend.service.name/port

	// 处理 spec.backend → spec.defaultBackend
	if backend, found, _ := unstructured.NestedMap(obj.Object, "spec", "backend"); found {
		unstructured.SetNestedMap(obj.Object, backend, "spec", "defaultBackend")
		unstructured.RemoveNestedField(obj.Object, "spec", "backend")
	}

	// 处理 rules 中的 backend
	rules, found, _ := unstructured.NestedSlice(obj.Object, "spec", "rules")
	if !found {
		return
	}

	for i, rule := range rules {
		ruleMap, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}

		http, found, _ := unstructured.NestedMap(ruleMap, "http")
		if !found {
			continue
		}

		paths, found, _ := unstructured.NestedSlice(http, "paths")
		if !found {
			continue
		}

		for j, path := range paths {
			pathMap, ok := path.(map[string]interface{})
			if !ok {
				continue
			}

			backend, found, _ := unstructured.NestedMap(pathMap, "backend")
			if !found {
				continue
			}

			// 转换 backend 结构
			serviceName, _, _ := unstructured.NestedString(backend, "serviceName")
			servicePort, _, _ := unstructured.NestedFieldNoCopy(backend, "servicePort")

			if serviceName != "" {
				newBackend := map[string]interface{}{
					"service": map[string]interface{}{
						"name": serviceName,
						"port": map[string]interface{}{},
					},
				}

				// 处理端口（可能是数字或字符串）
				switch v := servicePort.(type) {
				case int64:
					newBackend["service"].(map[string]interface{})["port"].(map[string]interface{})["number"] = v
				case string:
					newBackend["service"].(map[string]interface{})["port"].(map[string]interface{})["name"] = v
				}

				pathMap["backend"] = newBackend
			}

			// 确保 pathType 存在
			if _, found, _ := unstructured.NestedString(pathMap, "pathType"); !found {
				pathMap["pathType"] = "ImplementationSpecific"
			}

			paths[j] = pathMap
		}

		unstructured.SetNestedSlice(http, paths, "paths")
		unstructured.SetNestedMap(ruleMap, http, "http")
		rules[i] = ruleMap
	}

	unstructured.SetNestedSlice(obj.Object, rules, "spec", "rules")
}

// ConvertManifestSimple 简单的正则表达式转换（快速但不够精确）
func (c *APIConverter) ConvertManifestSimple(manifest string) string {
	// 这是一个快速的基于正则的转换方法
	result := manifest

	// 定义转换规则
	replacements := map[string]string{
		`apiVersion:\s*extensions/v1beta1\s*\nkind:\s*Deployment`:     "apiVersion: apps/v1\nkind: Deployment",
		`apiVersion:\s*extensions/v1beta1\s*\nkind:\s*DaemonSet`:      "apiVersion: apps/v1\nkind: DaemonSet",
		`apiVersion:\s*extensions/v1beta1\s*\nkind:\s*ReplicaSet`:     "apiVersion: apps/v1\nkind: ReplicaSet",
		`apiVersion:\s*apps/v1beta1\s*\nkind:\s*Deployment`:           "apiVersion: apps/v1\nkind: Deployment",
		`apiVersion:\s*apps/v1beta1\s*\nkind:\s*StatefulSet`:          "apiVersion: apps/v1\nkind: StatefulSet",
		`apiVersion:\s*apps/v1beta2\s*\nkind:\s*Deployment`:           "apiVersion: apps/v1\nkind: Deployment",
		`apiVersion:\s*apps/v1beta2\s*\nkind:\s*StatefulSet`:          "apiVersion: apps/v1\nkind: StatefulSet",
		`apiVersion:\s*apps/v1beta2\s*\nkind:\s*DaemonSet`:            "apiVersion: apps/v1\nkind: DaemonSet",
		`apiVersion:\s*extensions/v1beta1\s*\nkind:\s*Ingress`:        "apiVersion: networking.k8s.io/v1\nkind: Ingress",
		`apiVersion:\s*networking.k8s.io/v1beta1\s*\nkind:\s*Ingress`: "apiVersion: networking.k8s.io/v1\nkind: Ingress",
		`apiVersion:\s*extensions/v1beta1\s*\nkind:\s*NetworkPolicy`:  "apiVersion: networking.k8s.io/v1\nkind: NetworkPolicy",
	}

	for pattern, replacement := range replacements {
		re := regexp.MustCompile(pattern)
		if re.MatchString(result) {
			log.Printf("🔄 检测到过时 API，正在转换: %s", pattern[:50])
			result = re.ReplaceAllString(result, replacement)
		}
	}

	return result
}
