// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package autoscalingupdatepolicy


type AutoscalingUpdatePolicyInstanceRefresh struct {
	// Refresh preferences, CloudFormation field names.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#preferences AutoscalingUpdatePolicy#preferences}
	Preferences *AutoscalingUpdatePolicyInstanceRefreshPreferences `field:"optional" json:"preferences" yaml:"preferences"`
	// `Rolling` (default) or `ReplaceRootVolume`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/autoscaling_update_policy#strategy AutoscalingUpdatePolicy#strategy}
	Strategy *string `field:"optional" json:"strategy" yaml:"strategy"`
}

