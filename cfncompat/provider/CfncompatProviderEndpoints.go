// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package provider


type CfncompatProviderEndpoints struct {
	// Override the default EC2 Auto Scaling service endpoint URL, used by the cfncompat_autoscaling_update_policy resource (which also uses the ec2 override to resolve launch template versions).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#autoscaling CfncompatProvider#autoscaling}
	Autoscaling *string `field:"optional" json:"autoscaling" yaml:"autoscaling"`
	// Override the default EC2 service endpoint URL, used by the cfncompat_availability_zones data source and by cfncompat_wait_condition to read an EC2 instance target's launch time.
	//
	// The override applies to every region, including one named by an explicit `region` argument on cfncompat_availability_zones -- the request is still signed for that region, but always sent to this endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#ec2 CfncompatProvider#ec2}
	Ec2 *string `field:"optional" json:"ec2" yaml:"ec2"`
	// Override the default Lambda service endpoint URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#lambda CfncompatProvider#lambda}
	Lambda *string `field:"optional" json:"lambda" yaml:"lambda"`
	// Override the default Route 53 service endpoint URL, used only by the AWS::Route53::HostedZone::Id existence check of the SSM parameter data sources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#route53 CfncompatProvider#route53}
	Route53 *string `field:"optional" json:"route53" yaml:"route53"`
	// Override the default S3 service endpoint URL, used by cfncompat_custom_resource and the wait-condition resources (path-style addressing is used with an override).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#s3 CfncompatProvider#s3}
	S3 *string `field:"optional" json:"s3" yaml:"s3"`
	// Override the default Secrets Manager service endpoint URL, used by the cfncompat_secretsmanager_secret_value data source.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#secretsmanager CfncompatProvider#secretsmanager}
	Secretsmanager *string `field:"optional" json:"secretsmanager" yaml:"secretsmanager"`
	// Override the default SNS service endpoint URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#sns CfncompatProvider#sns}
	Sns *string `field:"optional" json:"sns" yaml:"sns"`
	// Override the default Systems Manager (SSM) service endpoint URL, used by the cfncompat_ssm_parameter_value, cfncompat_ssm_parameter_list_value and cfncompat_ssm_secure_parameter_value data sources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#ssm CfncompatProvider#ssm}
	Ssm *string `field:"optional" json:"ssm" yaml:"ssm"`
	// Override the default STS service endpoint URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs#sts CfncompatProvider#sts}
	Sts *string `field:"optional" json:"sts" yaml:"sts"`
}

