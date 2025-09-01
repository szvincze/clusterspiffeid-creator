package main

import (
	"context"
	"log"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
)

func main() {
	// In-cluster config (NOT from kubeconfig file)
	config, err := rest.InClusterConfig()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// Dynamic client
	dynClient, err := dynamic.NewForConfig(config)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// CRD information
	gvr := schema.GroupVersionResource{
		Group:    "spire.spiffe.io",
		Version:  "v1alpha1",
		Resource: "clusterspiffeids",
	}

	// Creating CR
	cr := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "spire.spiffe.io/v1alpha1",
			"kind":       "ClusterSPIFFEID",
			"metadata": map[string]interface{}{
				"name": "nsm-workloads",
			},
			"spec": map[string]interface{}{
				"spiffeIDTemplate":     "spiffe://k8s.nsm/ns/{{.PodMeta.Namespace}}/pod/{{.PodMeta.Name}}",
				"autoPopulateDNSNames": true,
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"spiffe.io/spiffe-id": "true",
					},
				},
			},
		},
	}

	result, err := dynClient.Resource(gvr).Create(
		context.TODO(),
		cr,
		metav1.CreateOptions{},
	)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			log.Printf("ClusterSPIFFEID 'nsm-workloads' already exists, skipping creation.\n")
			return
		}
		log.Fatalf("Error: %v", err)
	}
	log.Printf("ClusterSPIFFEID created: %s\n", result.GetName())
}
