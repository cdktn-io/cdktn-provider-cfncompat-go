// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package waitcondition

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type WaitConditionConfig struct {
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
	// `cfncompat_wait_condition_handle.<name>.id`. The id's key records when the handle's URL expires; Create errors before waiting when that is earlier than the end of the timeout, and names both times. Changing it replaces the wait.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#handle_id WaitCondition#handle_id}
	HandleId *string `field:"required" json:"handleId" yaml:"handleId"`
	// CloudFormation `Count`: SUCCESS signals required, at least 1. Defaults to 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#signal_count WaitCondition#signal_count}
	SignalCount *float64 `field:"optional" json:"signalCount" yaml:"signalCount"`
	// The resource whose CreationPolicy this is.
	//
	// Omit for a plain WaitCondition. Adding, removing or changing `type` or `id` replaces the wait.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#target WaitCondition#target}
	Target *WaitConditionTarget `field:"optional" json:"target" yaml:"target"`
	// Seconds to wait, 1-43200 (CloudFormation's 12-hour maximum). Defaults to 300 (`PT5M`, the CreationPolicy default).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/resources/wait_condition#timeout WaitCondition#timeout}
	Timeout *float64 `field:"optional" json:"timeout" yaml:"timeout"`
}

