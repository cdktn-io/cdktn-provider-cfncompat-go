// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datacfncompatssmsecureparametervalue

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataCfncompatSsmSecureParameterValueConfig struct {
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
	// Names are case-sensitive. CloudFormation cannot read a secure string from another account or a public parameter; this data source is a superset there, because `GetParameter` is.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_secure_parameter_value#name DataCfncompatSsmSecureParameterValue#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Pin the read to a [parameter label](https://docs.aws.amazon.com/systems-manager/latest/userguide/sysman-paramstore-labels.html). Mutually exclusive with `version`.
	//
	// ~> A **cfncompat extension, not a polyfill**: a label in an `ssm-secure` reference is rejected by CloudFormation with *"Incorrect format is used in the following SSM reference"* (T8e). A synthesis backend must never emit it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_secure_parameter_value#label DataCfncompatSsmSecureParameterValue#label}
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Suppress the per-read warning that the decrypted value is stored in Terraform state.
	//
	// Defaults to `false`. Set it to `true` once the state-exposure trade-off has been consciously accepted (for example under OpenTofu state encryption), so the warning does not drown out real diagnostics on every plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_secure_parameter_value#suppress_state_warning DataCfncompatSsmSecureParameterValue#suppress_state_warning}
	SuppressStateWarning interface{} `field:"optional" json:"suppressStateWarning" yaml:"suppressStateWarning"`
	// Pin the read to a specific parameter version, as the `version` segment of `{{resolve:ssm-secure:name:version}}` does.
	//
	// Mutually exclusive with `label`. Unset means the latest version at read time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/ssm_secure_parameter_value#version DataCfncompatSsmSecureParameterValue#version}
	Version *float64 `field:"optional" json:"version" yaml:"version"`
}

