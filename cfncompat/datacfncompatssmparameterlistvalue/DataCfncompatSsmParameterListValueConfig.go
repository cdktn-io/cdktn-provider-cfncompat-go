// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datacfncompatssmparameterlistvalue

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataCfncompatSsmParameterListValueConfig struct {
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
	// The Systems Manager parameter name, or its full ARN.
	//
	// A parameter shared from another AWS account must be given as its full ARN. Names are case-sensitive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#name DataCfncompatSsmParameterListValue#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A regular expression **every element** must match in full.
	//
	// ~> A **cfncompat extension, not a polyfill.** CloudFormation's `AllowedPattern` on an SSM-typed `Parameter` validates the parameter **name**, not the resolved value (T2); it has no custom-regex validation of resolved SSM values at all. A synthesis backend must not map a `CfnParameter`'s constraints onto this argument.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#allowed_pattern DataCfncompatSsmParameterListValue#allowed_pattern}
	AllowedPattern *string `field:"optional" json:"allowedPattern" yaml:"allowedPattern"`
	// The exact set of values **every element** may take.
	//
	// ~> A **cfncompat extension, not a polyfill**, for the same reason as `allowed_pattern` (T2).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#allowed_values DataCfncompatSsmParameterListValue#allowed_values}
	AllowedValues *[]*string `field:"optional" json:"allowedValues" yaml:"allowedValues"`
	// Pin the read to a [parameter label](https://docs.aws.amazon.com/systems-manager/latest/userguide/sysman-paramstore-labels.html). Mutually exclusive with `version`.
	//
	// ~> A **cfncompat extension, not a polyfill**: CloudFormation supports Systems Manager labels nowhere -- neither in a dynamic reference (T6d) nor behind a typed parameter (T1c). A synthesis backend translating CloudFormation input must never emit it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#label DataCfncompatSsmParameterListValue#label}
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Whether an AWS-specific `value_type` also checks that every element **exists** in this account and region, as CloudFormation does.
	//
	// Defaults to `true`. The check is one batched API call for the whole list (`route53:GetHostedZone` excepted -- Route 53 has no batch read, so that one costs a call per distinct id).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#validate DataCfncompatSsmParameterListValue#validate}
	Validate interface{} `field:"optional" json:"validate" yaml:"validate"`
	// The CloudFormation **inner type** of `AWS::SSM::Parameter::Value<...>`, which decides how each element of the resolved list is validated. Defaults to `List<String>`.
	//
	// `List<String>` and `CommaDelimitedList` apply no per-element type validation. Every `List<AWS::...>` value checks each element both syntactically and -- unless `validate = false` -- for existence, in one batched API call. CloudFormation has no `List<AWS::EC2::KeyPair::KeyName>`, so neither does this data source. Valid values:
	//
	// - `CommaDelimitedList`
	// - `List<AWS::EC2::AvailabilityZone::Name>`
	// - `List<AWS::EC2::Image::Id>`
	// - `List<AWS::EC2::Instance::Id>`
	// - `List<AWS::EC2::SecurityGroup::GroupName>`
	// - `List<AWS::EC2::SecurityGroup::Id>`
	// - `List<AWS::EC2::Subnet::Id>`
	// - `List<AWS::EC2::VPC::Id>`
	// - `List<AWS::EC2::Volume::Id>`
	// - `List<AWS::Route53::HostedZone::Id>`
	// - `List<String>`
	//
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#value_type DataCfncompatSsmParameterListValue#value_type}
	ValueType *string `field:"optional" json:"valueType" yaml:"valueType"`
	// Pin the read to a specific parameter version.
	//
	// Mutually exclusive with `label`. Unset means the latest version at read time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_parameter_list_value#version DataCfncompatSsmParameterListValue#version}
	Version *float64 `field:"optional" json:"version" yaml:"version"`
}

