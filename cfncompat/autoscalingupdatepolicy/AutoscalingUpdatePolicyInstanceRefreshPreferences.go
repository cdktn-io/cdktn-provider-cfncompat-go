// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package autoscalingupdatepolicy


type AutoscalingUpdatePolicyInstanceRefreshPreferences struct {
	// CloudWatch alarms that fail the refresh (and so roll it back) when they go into ALARM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#alarm_specification AutoscalingUpdatePolicy#alarm_specification}
	AlarmSpecification *AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecification `field:"optional" json:"alarmSpecification" yaml:"alarmSpecification"`
	// Seconds. Defaults to 0.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#bake_time AutoscalingUpdatePolicy#bake_time}
	BakeTime *float64 `field:"optional" json:"bakeTime" yaml:"bakeTime"`
	// Seconds; requires `checkpoint_percentages`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#checkpoint_delay AutoscalingUpdatePolicy#checkpoint_delay}
	CheckpointDelay *float64 `field:"optional" json:"checkpointDelay" yaml:"checkpointDelay"`
	// Strictly ascending, 1-100.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#checkpoint_percentages AutoscalingUpdatePolicy#checkpoint_percentages}
	CheckpointPercentages *[]*float64 `field:"optional" json:"checkpointPercentages" yaml:"checkpointPercentages"`
	// Seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#instance_warmup AutoscalingUpdatePolicy#instance_warmup}
	InstanceWarmup *float64 `field:"optional" json:"instanceWarmup" yaml:"instanceWarmup"`
	// 100-200, at most 100 above `min_healthy_percentage`, which it requires.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#max_healthy_percentage AutoscalingUpdatePolicy#max_healthy_percentage}
	MaxHealthyPercentage *float64 `field:"optional" json:"maxHealthyPercentage" yaml:"maxHealthyPercentage"`
	// 0-100.
	//
	// When neither healthy percentage is set, both come from the group's instance maintenance policy, else 100/110 (`Rolling`) or 90/100 (`ReplaceRootVolume`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#min_healthy_percentage AutoscalingUpdatePolicy#min_healthy_percentage}
	MinHealthyPercentage *float64 `field:"optional" json:"minHealthyPercentage" yaml:"minHealthyPercentage"`
	// `Refresh`, `Ignore` or `Wait`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#scale_in_protected_instances AutoscalingUpdatePolicy#scale_in_protected_instances}
	ScaleInProtectedInstances *string `field:"optional" json:"scaleInProtectedInstances" yaml:"scaleInProtectedInstances"`
	// Defaults to `true` (CloudFormation's default; the API's is `false`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#skip_matching AutoscalingUpdatePolicy#skip_matching}
	SkipMatching interface{} `field:"optional" json:"skipMatching" yaml:"skipMatching"`
	// `Terminate`, `Ignore` or `Wait`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#standby_instances AutoscalingUpdatePolicy#standby_instances}
	StandbyInstances *string `field:"optional" json:"standbyInstances" yaml:"standbyInstances"`
}

