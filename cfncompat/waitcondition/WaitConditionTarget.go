// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package waitcondition


type WaitConditionTarget struct {
	// Instance id, or Auto Scaling group name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#id WaitCondition#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"required" json:"id" yaml:"id"`
	// `AWS::EC2::Instance` or `AWS::AutoScaling::AutoScalingGroup`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#type WaitCondition#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Auto Scaling groups only: `AutoScalingCreationPolicy.MinSuccessfulInstancesPercent`, 0-100, default 100. Success needs the smallest number of signals whose share of `signal_count`, rounded to a tenth of a percent, reaches it (5 instances at 50 need 3). FAILURE signals fail the wait only once success is impossible. The AWS docs do not state this, but CloudFormation did it in a comparison run (RFC 008 section 5).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#min_successful_instances_percent WaitCondition#min_successful_instances_percent}
	MinSuccessfulInstancesPercent *float64 `field:"optional" json:"minSuccessfulInstancesPercent" yaml:"minSuccessfulInstancesPercent"`
}

