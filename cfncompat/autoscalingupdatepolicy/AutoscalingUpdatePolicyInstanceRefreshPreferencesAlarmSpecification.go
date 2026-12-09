// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package autoscalingupdatepolicy


type AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecification struct {
	// Alarm names, at most 10.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#alarms AutoscalingUpdatePolicy#alarms}
	Alarms *[]*string `field:"optional" json:"alarms" yaml:"alarms"`
}

