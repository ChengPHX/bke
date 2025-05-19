package bkeconfig

import (
	"context"

	"gopkg.openfuyao.cn/bkecommon"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gopkg.openfuyao.cn/bkeadm/pkg/executor/k8s"
	"gopkg.openfuyao.cn/bkeadm/pkg/global"
)

func SetBKEConfig(data map[string]string) (err error) {
	if global.K8s == nil {
		global.K8s, err = k8s.NewKubernetesClient("")
		if err != nil {
			return err
		}
	}
	client := global.K8s.GetClient()
	ns := "cluster-system"

	// k8s configmap
	cm, err := client.CoreV1().ConfigMaps(ns).Get(context.TODO(), bkecommon.BKEClusterConfigFileName, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			cm = &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{
					Name:      bkecommon.BKEClusterConfigFileName,
					Namespace: ns,
				},
				Data: data,
			}
			_, err = client.CoreV1().ConfigMaps(ns).Create(context.TODO(), cm, metav1.CreateOptions{})
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}
	return nil
}
