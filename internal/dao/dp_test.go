// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
)

func TestHasConfigMap(t *testing.T) {
	uu := map[string]struct {
		spec v1.PodSpec
		name string
		e    bool
	}{
		"none": {
			name: "cm1",
		},
		"volume": {
			spec: v1.PodSpec{
				Volumes: []v1.Volume{
					{Name: "v1", VolumeSource: v1.VolumeSource{
						ConfigMap: &v1.ConfigMapVolumeSource{LocalObjectReference: v1.LocalObjectReference{Name: "cm1"}},
					}},
				},
			},
			name: "cm1",
			e:    true,
		},
		"projected": {
			spec: v1.PodSpec{
				Volumes: []v1.Volume{
					{Name: "v1", VolumeSource: v1.VolumeSource{
						Projected: &v1.ProjectedVolumeSource{
							Sources: []v1.VolumeProjection{
								{ServiceAccountToken: &v1.ServiceAccountTokenProjection{Path: "token"}},
								{ConfigMap: &v1.ConfigMapProjection{LocalObjectReference: v1.LocalObjectReference{Name: "cm1"}}},
							},
						},
					}},
				},
			},
			name: "cm1",
			e:    true,
		},
		"projected-other": {
			spec: v1.PodSpec{
				Volumes: []v1.Volume{
					{Name: "v1", VolumeSource: v1.VolumeSource{
						Projected: &v1.ProjectedVolumeSource{
							Sources: []v1.VolumeProjection{
								{ConfigMap: &v1.ConfigMapProjection{LocalObjectReference: v1.LocalObjectReference{Name: "cm2"}}},
								{Secret: &v1.SecretProjection{LocalObjectReference: v1.LocalObjectReference{Name: "cm1"}}},
							},
						},
					}},
				},
			},
			name: "cm1",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, hasConfigMap(&u.spec, u.name))
		})
	}
}

func TestHasSecret(t *testing.T) {
	uu := map[string]struct {
		spec v1.PodSpec
		name string
		e    bool
	}{
		"none": {
			name: "s1",
		},
		"volume": {
			spec: v1.PodSpec{
				Volumes: []v1.Volume{
					{Name: "v1", VolumeSource: v1.VolumeSource{
						Secret: &v1.SecretVolumeSource{SecretName: "s1"},
					}},
				},
			},
			name: "s1",
			e:    true,
		},
		"projected": {
			spec: v1.PodSpec{
				Volumes: []v1.Volume{
					{Name: "v1", VolumeSource: v1.VolumeSource{
						Projected: &v1.ProjectedVolumeSource{
							Sources: []v1.VolumeProjection{
								{ConfigMap: &v1.ConfigMapProjection{LocalObjectReference: v1.LocalObjectReference{Name: "cm1"}}},
								{Secret: &v1.SecretProjection{LocalObjectReference: v1.LocalObjectReference{Name: "s1"}}},
							},
						},
					}},
				},
			},
			name: "s1",
			e:    true,
		},
		"projected-other": {
			spec: v1.PodSpec{
				Volumes: []v1.Volume{
					{Name: "v1", VolumeSource: v1.VolumeSource{
						Projected: &v1.ProjectedVolumeSource{
							Sources: []v1.VolumeProjection{
								{ConfigMap: &v1.ConfigMapProjection{LocalObjectReference: v1.LocalObjectReference{Name: "s1"}}},
								{Secret: &v1.SecretProjection{LocalObjectReference: v1.LocalObjectReference{Name: "s2"}}},
							},
						},
					}},
				},
			},
			name: "s1",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			ok, err := hasSecret(nil, &u.spec, "default", u.name, false)
			require.NoError(t, err)
			assert.Equal(t, u.e, ok)
		})
	}
}
