// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package autoscalingupdatepolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AutoscalingUpdatePolicyConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Name of the Auto Scaling group to roll. Changing it replaces this resource (no roll).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#auto_scaling_group_name AutoscalingUpdatePolicy#auto_scaling_group_name}
	AutoScalingGroupName *string `field:"required" json:"autoScalingGroupName" yaml:"autoScalingGroupName"`
	// The CloudFormation roll-trigger properties of the group rendered as strings (for RollingUpdate: launch configuration, launch template, subnets, placement group;
	//
	// for InstanceRefresh also the mixed instances policy and availability zones). A change in any value rolls the group. With `rolling_update`, skip matching is used only when `launch_template` is the sole changed key: any other changed key replaces every instance, as CloudFormation does.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#triggers AutoscalingUpdatePolicy#triggers}
	Triggers *map[string]*string `field:"required" json:"triggers" yaml:"triggers"`
	// CloudFormation `AutoScalingInstanceRefresh`, passed through with CloudFormation's defaults sent explicitly (they differ from the API's).
	//
	// Exactly one of `rolling_update` and `instance_refresh`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#instance_refresh AutoscalingUpdatePolicy#instance_refresh}
	InstanceRefresh *AutoscalingUpdatePolicyInstanceRefresh `field:"optional" json:"instanceRefresh" yaml:"instanceRefresh"`
	// The launch template the group should run, passed as the refresh's desired configuration.
	//
	// Exactly one of `launch_template_id` and `launch_template_name`. Conflicts with `mixed_instances_policy_json`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#launch_template AutoscalingUpdatePolicy#launch_template}
	LaunchTemplate *AutoscalingUpdatePolicyLaunchTemplate `field:"optional" json:"launchTemplate" yaml:"launchTemplate"`
	// The group's `MixedInstancesPolicy` in CloudFormation's shape, as JSON (`jsonencode`), passed as the refresh's desired configuration.
	//
	// Launch template versions in it follow the same rules as `launch_template.version`. Conflicts with `launch_template`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#mixed_instances_policy_json AutoscalingUpdatePolicy#mixed_instances_policy_json}
	MixedInstancesPolicyJson *string `field:"optional" json:"mixedInstancesPolicyJson" yaml:"mixedInstancesPolicyJson"`
	// CloudFormation `AutoScalingRollingUpdate`, translated at apply time into instance refresh preferences against the group's live desired capacity.
	//
	// Exactly one of `rolling_update` and `instance_refresh`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#rolling_update AutoscalingUpdatePolicy#rolling_update}
	RollingUpdate *AutoscalingUpdatePolicyRollingUpdate `field:"optional" json:"rollingUpdate" yaml:"rollingUpdate"`
	// Seconds to wait for the refresh, 1-129600.
	//
	// Defaults to 129600 (36 hours, CloudFormation's bound). On expiry the refresh is rolled back (or cancelled) and the apply fails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#timeout AutoscalingUpdatePolicy#timeout}
	Timeout *float64 `field:"optional" json:"timeout" yaml:"timeout"`
}

