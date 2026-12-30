---
layout: "netapp_cloudmanager"
page_title: "NetApp_CloudManager: netapp_cloudmanager_connector_gcp"
sidebar_current: "docs-netapp-cloudmanager-resource-connector-gcp"
description: |-
  Provides a NetApp_CloudManager connector GCP resource. This can be used to create a new Cloud Manager Connector in GCP.
---

# netapp-cloudmanager_connector_gcp

Provides a NetApp_CloudManager connector GCP resource. This can be used to create a new Cloud Manager Connector in GCP.
In order to use that resource, you should have a service account key file. The minimum required policy can be found here: [Connector deployment policy for GCP](https://occm-sample-policies.s3.amazonaws.com/Setup_As_Service_3.7.3_GCP.yaml).
The service account for the Connector VM instance must have the permissions defined in [Cloud Manager policy for GCP](https://occm-sample-policies.s3.amazonaws.com/Policy_for_Cloud_Manager_3.8.0_GCP.yaml)

<!---
i think we need to create section for terraform and point to there
-->

## Example Usages

**Create netapp-cloudmanager_connector_gcp:**

```
resource "netapp-cloudmanager_connector_gcp" "cl-occm-gcp" {
  provider = netapp-cloudmanager
  name = "occm-gcp"
  project_id = "xxxxxxx"
  zone = "us-east4-b"
  company = "NetApp"
  service_account_email = "xxxxxxxxxxxxxxxx"
  service_account_path = "gcp_creds.json"
  account_id = "account-moKEW1b5"
  gcp_block_project_ssh_keys = true
  gcp_serial_port_enable = true
  gcp_enable_os_login = false
  gcp_enable_os_login_sk = false
}
```

## Argument Reference

Arguments marked with “Forces new resource” will cause the resource to be recreated if their value is changed after creation.

The following arguments are supported:

* `name` - (Required, Forces new resource) The name of the Cloud Manager Connector.
* `project_id` - (Required, Forces new resource) The GCP project_id where the connector will be created.
* `zone` - (Required, Forces new resource) The GCP zone where the Connector will be created.
* `company` - (Required, Forces new resource) The name of the company of the user.
* `service_account_email` - (Required, Forces new resource) The email of the service_account for the connector instance. This service account is used to allow the Connector to create Cloud Volume ONTAP.
* `service_account_path` - (Optional, Forces new resource) The local path of the service_account JSON file for GCP authorization purposes. This service account is used to create the Connector in GCP. Conflicts with `service_account_key`. It does not need to be set when using the user application default credential authentication by running the command gcloud auth application-default login..
* `service_account_key` - (Optional) A JSON string for the service account key for GCP authorization purposes. This service account is used to create the Connector in GCP. Conflicts with `service_account_path`. It does not need to be set when using the user application default credential authentication by running the command gcloud auth application-default login.
* `subnet_id` - (Optional, Forces new resource) The name of the subnet for the virtual machine. The default value is "Default". Two formats are supported: either <subnetID> or projects/<projectID>/regions/<region>/subnetworks/<subnetID>. 
* `network_project_id` - (Optional, Forces new resource) The project id in GCP associated with the Subnet. If not provided, it’s assumed that the Subnet is within the previously specified project id.
* `machine_type` - (Optional, Forces new resource) The machine_type for the Connector VM. The default value is "n2-standard-8"
* `firewall_tags` - (Optional, Forces new resource) Indicates whether to add firewall_tags to the connector VM (HTTP and HTTPS). The default is "true". If true, "firewall-tag-bvsu", "http-server", "https-server" are set as tags, and they can't be managed using tag options.
* `associate_public_ip` - (Optional, Forces new resource) Indicates whether to associate a public IP address to the virtual machine. The default is "true"
* `proxy_url` - (Optional, Forces new resource) The proxy URL, if using a proxy to connect to the internet.
* `proxy_user_name` - (Optional, Forces new resource) The proxy user name, if using a proxy to connect to the internet.
* `proxy_password` - (Optional, Forces new resource) The proxy password, if using a proxy to connect to the internet.
* `proxy_certificates` - (Optional, Forces new resource) The proxy certificates. A list of certificate file names.
* `account_id` - (Optional, Forces new resource) The NetApp account ID that the Connector will be associated with. If not provided, Cloud Manager uses the first account. If no account exists, Cloud Manager creates a new account. You can find the account ID in the account tab of Cloud Manager at [https://console.bluexp.netapp.com/](https://console.bluexp.netapp.com/).
* `tags` - (Optional) The list of network tags.
* `labels` - (Optional) The map of labels.
* `gcp_block_project_ssh_keys` - (Optional) Block project-wide SSH keys. Default value is false. Reference: [Block project SSH keys from a VM after VM creation](https://cloud.google.com/compute/docs/connect/restrict-ssh-keys#after-vm-creation)
* `gcp_serial_port_enable` - (Optional) Enable the Serial Console Port. Default value is true. Reference: [Disabling interactive serial console access](https://cloud.google.com/compute/docs/troubleshooting/troubleshooting-using-serial-console#disabling_interactive_serial_console_on_a_particular_instance_or_project)
* `gcp_enable_os_login` - (Optional) Enable OS login. Default value is true. Reference: [Enable OS Login](https://cloud.google.com/compute/docs/oslogin/set-up-oslogin#enable_os_login)
* `gcp_enable_os_login_sk` - (Optional) Enable OS login with security keys. Default value is true. Reference: [Enable security keys with OS Login](https://cloud.google.com/compute/docs/oslogin/security-keys)

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - The name of the virtual machine.
* `client_id` - (Computed) The unique client ID of the Connector. Can be used in other resources.
* `account_id` - (Computed) The NetApp tenancy account ID.

