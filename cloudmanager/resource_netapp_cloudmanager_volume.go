package cloudmanager

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform/helper/schema"
	"github.com/hashicorp/terraform/helper/validation"
)

func resourceCVOVolume() *schema.Resource {
	return &schema.Resource{
		Create: resourceCVOVolumeCreate,
		Read:   resourceCVOVolumeRead,
		Delete: resourceCVOVolumeDelete,
		Exists: resourceCVOVolumeExists,
		Update: resourceCVOVolumeUpdate,
		Importer: &schema.ResourceImporter{
			State: resourceVolumeImport,
		},
		CustomizeDiff: resourceVolumeCustomizeDiff,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"working_environment_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"working_environment_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"svm_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"aggregate_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"size": {
				Type:     schema.TypeFloat,
				Required: true,
			},
			"unit": {
				Type:     schema.TypeString,
				Required: true,
			},
			"snapshot_policy_name": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "default",
			},
			"enable_thin_provisioning": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_compression": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_deduplication": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"client_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"export_policy_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"export_policy_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"export_policy_ip": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"export_policy_nfs_version": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"export_policy_rule_access_control": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"readonly", "readwrite", "none"}, false),
			},
			"export_policy_rule_super_user": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"iops": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"throughput": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"provider_volume_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"capacity_tier": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"S3", "Blob", "cloudStorage", "none"}, false),
			},
			"tiering_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"none", "snapshot_only", "auto", "all"}, false),
				Default:      "auto",
			},
			"volume_protocol": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"nfs", "cifs", "iscsi"}, false),
				Default:      "nfs",
			},
			"share_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"permission": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"users": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"igroups": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"os_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"comment": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"deployment_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Standard", "Restricted"}, false),
				Default:      "Standard",
			},
			"connector_ip": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tenant_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"initiator": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"alias": {
							Type:     schema.TypeString,
							Required: true,
						},
						"iqn": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"snapshot_policy": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"schedule": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"schedule_type": {
										Type:         schema.TypeString,
										ValidateFunc: validation.StringInSlice([]string{"5min", "8hour", "hourly", "daily", "weekly", "monthly"}, true),
										Required:     true,
										ForceNew:     true,
									},
									"retention": {
										Type:     schema.TypeInt,
										Required: true,
										ForceNew: true,
									},
								},
							},
						},
					},
				},
			},
			"avs_integration": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"private_cloud_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"resource_group": {
							Type:     schema.TypeString,
							Required: true,
						},
						"cluster_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"datastore_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"datastore_size_capacity": {
							Type:        schema.TypeFloat,
							Required:    true,
							Description: "The size of the datastore. Must be equal to the LUN size.",
						},
						"datastore_size_unit": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"Byte", "KB", "MB", "GB", "TB"}, false),
							Description:  "The unit of the datastore size: ['Byte', 'KB', 'MB', 'GB', 'TB'].",
						},
					},
				},
			},
			"sync_avs_hosts": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Description: "Sync AVS hosts iSCSI configuration. This is a separate operation from setup-avs/remove-avs. " +
					"When hosts are added to or removed from the AVS cluster, use this to re-sync iSCSI configuration on the current cluster hosts. " +
					"The sync is only triggered when field values in this block change. " +
					"To force a re-sync without changing actual values, update the 'sync_trigger' field (e.g., increment a counter or set a new timestamp or just some dummy value).",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"private_cloud_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "The name of the AVS private cloud.",
						},
						"resource_group": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "The resource group of the AVS private cloud.",
						},
						"cluster_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "The name of the AVS cluster.",
						},
						"sync_trigger": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "An arbitrary value that, when changed, forces a re-sync of AVS hosts. Change this value (e.g., increment a number or set a new timestamp) to trigger a re-sync without modifying other fields.",
						},
					},
				},
			},
		},
	}
}

func resourceCVOVolumeCreate(d *schema.ResourceData, meta interface{}) error {
	log.Printf("Creating volume: %s", d.Get("name").(string))

	client := meta.(*Client)
	clientID := d.Get("client_id").(string)

	var svm string
	var workingEnvironmentType string
	var createAggregateifNotExists bool
	volume := volumeRequest{}
	quote := quoteRequest{}

	// Check deployment mode
	isSaas, connectorIP, err := client.checkDeploymentMode(d, clientID)
	if err != nil {
		return err
	}

	quote.Name = d.Get("name").(string)
	quote.Size.Size = d.Get("size").(float64)
	quote.Size.Unit = d.Get("unit").(string)
	quote.SnapshotPolicyName = d.Get("snapshot_policy_name").(string)
	quote.ProviderVolumeType = d.Get("provider_volume_type").(string)
	if v, ok := d.GetOk("enable_deduplication"); ok {
		quote.EnableDeduplication = v.(bool)
		volume.EnableDeduplication = v.(bool)
	}
	if v, ok := d.GetOk("enable_thin_provisioning"); ok {
		quote.EnableThinProvisioning = v.(bool)
		volume.EnableThinProvisioning = v.(bool)
	}
	if v, ok := d.GetOk("enable_compression"); ok {
		quote.EnableCompression = v.(bool)
		volume.EnableCompression = v.(bool)
	}
	quote.VerifyNameUniqueness = true // hard code to always true
	if v, ok := d.GetOk("iops"); ok {
		quote.Iops = v.(int)
	}
	if v, ok := d.GetOk("throughput"); ok {
		quote.Throughput = v.(int)
	}
	if v, ok := d.GetOk("aggregate_name"); ok {
		quote.AggregateName = v.(string)
		volume.AggregateName = v.(string)
		createAggregateifNotExists = false
	} else {
		createAggregateifNotExists = true
	}
	if v, ok := d.GetOk("svm_name"); ok {
		svm = v.(string)
	}

	weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
	if err != nil {
		return err
	}
	volume.WorkingEnvironmentID = weInfo.PublicID
	volume.WorkingEnvironmentType = weInfo.WorkingEnvironmentType
	if svm == "" {
		if weInfo.SvmName != "" {
			svm = weInfo.SvmName
		} else {
			svm = "svm_" + weInfo.Name
		}
	}
	volume.SvmName = svm
	workingEnvironmentType = weInfo.WorkingEnvironmentType
	volume.WorkingEnvironmentType = workingEnvironmentType

	if workingEnvironmentType != "ON_PREM" {
		// Check if snapshot_nolicy_name exists
		if !client.findSnapshotPolicy(weInfo.PublicID, quote.SnapshotPolicyName, clientID, isSaas, connectorIP) {
			// If snapshot_policy_name does not exist, create the snapshot policy
			if v, ok := d.GetOk("snapshot_policy"); ok {
				policy := v.(*schema.Set)
				if policy.Len() > 0 {
					err := client.createSnapshotPolicy(weInfo.PublicID, quote.SnapshotPolicyName, policy, clientID, isSaas, connectorIP)
					if err != nil {
						return err
					}
				}
			}
		}
		quote.WorkingEnvironmentType = workingEnvironmentType
		quote.WorkingEnvironmentID = weInfo.PublicID
		quote.SvmName = svm
		if v, ok := d.GetOk("capacity_tier"); ok {
			if v.(string) != "none" {
				quote.CapacityTier = v.(string)
				volume.CapacityTier = v.(string)
				if v, ok = d.GetOk("tiering_policy"); ok {
					if v.(string) != "none" {
						quote.TieringPolicy = v.(string)
					}
				}
			}
		}
		// example of the export policy info in volume creation from the UI timeline. Be aware that it might be out of date as time changes.
		// Note that for update, export policy info has different structure.
		// "exportPolicyInfo": {
		// 	"policyType": "custom",
		// 	"rules": [
		// 	  {
		// 		"nfsVersion": [
		// 		  "nfs4",
		// 		  "nfs3"
		// 		],
		// 		"superuser": false,
		// 		"ruleAccessControl": "readonly",
		// 		"ips": [
		// 		  "0.0.0.0"
		// 		],
		// 		"index": 1
		// 	  }
		// 	]
		//   }
		if d.HasChange("export_policy_name") || d.HasChange("export_policy_type") || d.HasChange("export_policy_ip") || d.HasChange("export_policy_nfs_version") || d.HasChange("export_policy_rule_access_control") || d.HasChange("export_policy_rule_super_user") {
			var exportPolicyTypeOK, exportPolicyIPOK, exportPolicyNfsVersionOK, exportPolicyRuleAccessControlOK, exportPolicyRuleSuperUserOK bool
			var nfsVersion, policyIps []string
			if v, ok := d.GetOk("export_policy_name"); ok {
				volume.ExportPolicyInfo.Name = v.(string)
			}
			if v, ok := d.GetOk("export_policy_ip"); ok {
				ips := make([]string, 0, len(v.([]interface{})))
				for _, x := range v.([]interface{}) {
					ips = append(ips, x.(string))
				}
				policyIps = ips
				exportPolicyIPOK = true
			}
			if v, ok := d.GetOk("export_policy_nfs_version"); ok {
				nfs := make([]string, 0, v.(*schema.Set).Len())
				for _, x := range v.(*schema.Set).List() {
					nfs = append(nfs, x.(string))
				}
				nfsVersion = nfs
				exportPolicyNfsVersionOK = true
			}
			if _, ok := d.GetOk("export_policy_rule_access_control"); ok {
				exportPolicyRuleAccessControlOK = true
			}
			if _, ok := d.GetOkExists("export_policy_rule_super_user"); ok {
				exportPolicyRuleSuperUserOK = true
			}
			if v, ok := d.GetOk("export_policy_type"); ok {
				volume.ExportPolicyInfo.PolicyType = v.(string)
				exportPolicyTypeOK = true
			}
			if !exportPolicyTypeOK || !exportPolicyIPOK || !exportPolicyNfsVersionOK || !exportPolicyRuleAccessControlOK || !exportPolicyRuleSuperUserOK {
				return fmt.Errorf("export_policy_type, export_policy_ip, export_policy_nfs_version, export_policy_rule_access_control and export_policy_rule_super_user are required for export policy")
			}
			rules := make([]ExportPolicyRule, len(policyIps))
			for i, x := range policyIps {
				rules[i] = ExportPolicyRule{}
				eachRule := make([]string, 1)
				eachRule[0] = x
				rules[i].Ips = eachRule
				rules[i].NfsVersion = nfsVersion
				rules[i].SuperUser = d.Get("export_policy_rule_super_user").(bool)
				rules[i].RuleAccessControl = d.Get("export_policy_rule_access_control").(string)
				rules[i].Index = int32(i + 1)
			}
			volume.ExportPolicyInfo.Rules = rules
		}

		response, err := client.quoteVolume(quote, clientID, isSaas, connectorIP)
		if err != nil {
			log.Printf("Error quoting volume")
			return err
		}
		volume.NewAggregate = response["newAggregate"].(bool)
		volume.AggregateName = response["aggregateName"].(string)
		volume.NumOfDisks = response["numOfDisks"].(float64)
	}

	volume.ProviderVolumeType = d.Get("provider_volume_type").(string)
	volume.Name = d.Get("name").(string)
	volume.SnapshotPolicyName = d.Get("snapshot_policy_name").(string)
	volume.Size.Size = d.Get("size").(float64)
	volume.Size.Unit = d.Get("unit").(string)
	volumeProtocol := d.Get("volume_protocol").(string)
	if v, ok := d.GetOk("comment"); ok {
		volume.Comment = v.(string)
	}
	if v, ok := d.GetOk("iops"); ok {
		volume.Iops = v.(int)
	}
	if v, ok := d.GetOk("throughput"); ok {
		volume.Throughput = v.(int)
	}
	if o, ok := d.GetOk("tags"); ok {
		tags := make([]volumeTag, 0)
		for k, v := range o.(map[string]interface{}) {
			tag := volumeTag{}
			tag.TagKey = k
			tag.TagValue = v.(string)
			tags = append(tags, tag)
		}
		volume.VolumeTags = tags
	}
	if volumeProtocol == "cifs" {
		exist, err := client.checkCifsExists(workingEnvironmentType, volume.WorkingEnvironmentID, volume.SvmName, clientID, isSaas, connectorIP)
		if err != nil {
			return err
		}
		if !exist {
			return fmt.Errorf("cifs has not been set up yet")
		}
		if v, ok := d.GetOk("share_name"); ok {
			volume.ShareInfo.ShareName = v.(string)
		}
		if v, ok := d.GetOk("permission"); ok {
			volume.ShareInfo.AccessControl.Permission = v.(string)
		}
		if v, ok := d.GetOk("users"); ok {
			users := make([]string, 0, v.(*schema.Set).Len())
			for _, x := range v.(*schema.Set).List() {
				users = append(users, x.(string))
			}
			volume.ShareInfo.AccessControl.Users = users
		}
	} else if volumeProtocol == "iscsi" {
		isNewIgroup, _, err := createIscsiVolumeHelper(d, meta, isSaas, connectorIP)
		if err != nil {
			return err
		}
		if v, ok := d.GetOk("os_name"); ok {
			volume.IscsiInfo.OsName = v.(string)
		}
		if isNewIgroup {
			log.Print("Need to create igroup")
			igroups := d.Get("igroups").(*schema.Set)
			if igroups.Len() > 1 {
				return fmt.Errorf("can not create more than one new igroup")
			}
			if _, ok := d.GetOk("initiator"); !ok {
				return fmt.Errorf("initiator is required when creating new igroup")
			}
			volume.IscsiInfo.IgroupCreationRequest.IgroupName = igroups.List()[0].(string)
			if v, ok := d.GetOk("initiator"); ok {
				ini := v.(*schema.Set)
				if ini.Len() > 0 {
					initiators := make([]string, 0, ini.Len())
					for _, v := range expandInitiator(ini) {
						initiators = append(initiators, v.Iqn)
					}
					volume.IscsiInfo.IgroupCreationRequest.Initiators = initiators
				}
			}
		} else {
			if v, ok := d.GetOk("igroups"); ok {
				igroups := make([]string, 0, v.(*schema.Set).Len())
				for _, x := range v.(*schema.Set).List() {
					igroups = append(igroups, x.(string))
				}
				volume.IscsiInfo.Igroups = igroups
			}
		}
	}
	volume.WorkingEnvironmentType = workingEnvironmentType
	err = client.createVolume(volume, createAggregateifNotExists, clientID, isSaas, connectorIP)
	if err != nil {
		log.Print("Error creating volume")
		return err
	}
	res, err := client.getVolume(volume, clientID, isSaas, connectorIP)
	if err != nil {
		log.Print("Error reading volume after creation")
		return err
	}
	var createdVolume volumeResponse
	for _, vol := range res {
		if vol.SvmName == svm && vol.Name == d.Get("name") {
			d.SetId(vol.ID)
			createdVolume = vol
			break
		}
	}

	// Setup AVS integration if configured
	if v, ok := d.GetOk("avs_integration"); ok {
		avsConfigs := v.([]interface{})
		if len(avsConfigs) > 0 {
			avsConfig := avsConfigs[0].(map[string]interface{})
			avsRequest := buildAvsOnVolumeRequest(avsConfig)
			err = client.setupAvsOnVolume(volume.WorkingEnvironmentID, createdVolume.SvmName, createdVolume.Name, avsRequest, clientID, isSaas, connectorIP)
			if err != nil {
				return fmt.Errorf("volume '%s' was created successfully, but AVS integration setup failed: %s. Please re-run 'terraform apply' to retry AVS integration", createdVolume.Name, err)
			}
		}
	}

	// Sync AVS hosts if configured
	if v, ok := d.GetOk("sync_avs_hosts"); ok {
		syncConfigs := v.([]interface{})
		if len(syncConfigs) > 0 {
			syncConfig := syncConfigs[0].(map[string]interface{})
			syncRequest := syncAvsHostsRequest{
				PrivateCloudName: syncConfig["private_cloud_name"].(string),
				ResourceGroup:    syncConfig["resource_group"].(string),
				ClusterName:      syncConfig["cluster_name"].(string),
			}
			err = client.syncAvsHosts(volume.WorkingEnvironmentID, createdVolume.SvmName, createdVolume.Name, syncRequest, clientID, isSaas, connectorIP)
			if err != nil {
				return fmt.Errorf("error syncing AVS hosts: %s", err)
			}
		}
	}

	return resourceCVOVolumeRead(d, meta)
}

func resourceCVOVolumeRead(d *schema.ResourceData, meta interface{}) error {
	log.Printf("Fetching volume: %s", d.Get("name").(string))

	client := meta.(*Client)
	clientID := d.Get("client_id").(string)

	volume := volumeRequest{}

	// Check deployment mode
	isSaas, connectorIP, err := client.checkDeploymentMode(d, clientID)
	if err != nil {
		return err
	}

	var svm string
	if v, ok := d.GetOk("svm_name"); ok {
		svm = v.(string)
	}

	weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
	if err != nil {
		return fmt.Errorf("cannot find working environment")
	}
	volume.WorkingEnvironmentID = weInfo.PublicID
	volume.WorkingEnvironmentType = weInfo.WorkingEnvironmentType
	if svm == "" {
		if weInfo.SvmName != "" {
			svm = weInfo.SvmName
		} else {
			svm = "svm_" + weInfo.Name
		}
	}
	volume.SvmName = svm

	importing := false
	if strings.Contains(d.Id(), ",") {
		importing = true
	}

	if d.Id() != "" && !importing {
		volume.ID = d.Id()
		volume, err := client.getVolumeByID(volume, clientID, isSaas, connectorIP)
		if err != nil {
			log.Print("Error reading volume")
			return err
		}
		log.Printf("### Fetching volume: %#v", volume)
		if _, ok := d.GetOk("aggregate_name"); ok {
			d.Set("aggregate_name", volume.AggregateName)
		}
		if _, ok := d.GetOk("snapshot_policy_name"); ok {
			d.Set("snapshot_policy_name", volume.SnapshotPolicyName)
		}
		if _, ok := d.GetOk("enable_thin_provisioning"); ok {
			d.Set("enable_thin_provisioning", volume.EnableThinProvisioning)
		}
		// setting this two in create are not working right now.
		// if _, ok := d.GetOk("enable_deduplication"); ok {
		// 	d.Set("enable_deduplication", volume.EnableDeduplication)
		// }
		// if _, ok := d.GetOk("enable_compression"); ok {
		// 	d.Set("enable_compression", volume.EnableCompression)
		// }
		if _, ok := d.GetOk("export_policy_ip"); ok {
			d.Set("export_policy_ip", volume.ExportPolicyInfo.Ips)
		}
		if _, ok := d.GetOk("export_policy_nfs_version"); ok {
			d.Set("export_policy_nfs_version", volume.ExportPolicyInfo.NfsVersion)
		}
		if _, ok := d.GetOk("export_policy_type"); ok {
			d.Set("export_policy_type", volume.ExportPolicyInfo.PolicyType)
		}
		if v, ok := d.GetOk("provider_volume_type"); ok {
			d.Set("provider_volume_type", v.(string))
		}
		if _, ok := d.GetOk("comment"); ok {
			d.Set("comment", volume.Comment)
		}
		if v, ok := d.GetOk("capacity_tier"); ok {
			if v.(string) != "none" {
				d.Set("capacity_tier", volume.CapacityTier)
				if v, ok = d.GetOk("tiering_policy"); ok {
					if v.(string) != "none" {
						d.Set("tiering_policy", volume.TieringPolicy)
					}
				}
			}
		}
		if _, ok := d.GetOk("export_policy_name"); ok {
			d.Set("export_policy_name", volume.ExportPolicyInfo.Name)
		}
		if d.Get("unit") != "GB" {
			d.Set("size", convertSizeUnit(volume.Size.Size, volume.Size.Unit, d.Get("unit").(string)))
			d.Set("unit", d.Get("unit").(string))
		} else {
			d.Set("size", volume.Size.Size)
			d.Set("unit", volume.Size.Unit)
		}
		if d.Get("volume_protocol") == "cifs" {
			if _, ok := d.GetOk("share_name"); ok {
				if len(volume.ShareInfo) > 0 {
					d.Set("share_name", volume.ShareInfo[0].ShareName)
				}
			}
			if _, ok := d.GetOk("permission"); ok {
				if len(volume.ShareInfo) > 0 {
					if len(volume.ShareInfo[0].AccessControlList) > 0 {
						d.Set("permission", volume.ShareInfo[0].AccessControlList[0].Permission)
					}
				}
			}
			if _, ok := d.GetOk("users"); ok {
				if len(volume.ShareInfo) > 0 {
					if len(volume.ShareInfo[0].AccessControlList) > 0 {
						d.Set("users", volume.ShareInfo[0].AccessControlList[0].Users)
					}
				}
			}
		}
	} else {
		res, err := client.getVolume(volume, clientID, isSaas, connectorIP)
		if err != nil {
			log.Print("Error reading volume")
			return err
		}
		volFound := false
		var volume volumeResponse
		for _, vol := range res {
			if vol.Name == d.Get("name") {
				volFound = true
				volume = vol
				break
			}
		}
		if !volFound {
			return fmt.Errorf("error reading volume: volume doesn't exist")
		}

		log.Printf("### Fetching volume: %#v", volume)
		if d.Get("volume_protocol") == "cifs" {
			if _, ok := d.GetOk("share_name"); ok {
				if len(volume.ShareInfo) > 0 {
					d.Set("share_name", volume.ShareInfo[0].ShareName)
				}
			}
			if _, ok := d.GetOk("permission"); ok {
				if len(volume.ShareInfo) > 0 {
					if len(volume.ShareInfo[0].AccessControlList) > 0 {
						d.Set("permission", volume.ShareInfo[0].AccessControlList[0].Permission)
					}
				}
			}
			if _, ok := d.GetOk("users"); ok {
				if len(volume.ShareInfo) > 0 {
					if len(volume.ShareInfo[0].AccessControlList) > 0 {
						d.Set("users", volume.ShareInfo[0].AccessControlList[0].Users)
					}
				}
			}
		}

		d.Set("aggregate_name", volume.AggregateName)
		d.Set("export_policy_nfs_version", volume.ExportPolicyInfo.NfsVersion)
		d.Set("export_policy_type", volume.ExportPolicyInfo.PolicyType)
		d.Set("provider_volume_type", volume.ProviderVolumeType)
		d.Set("comment", volume.Comment)
		d.Set("export_policy_name", volume.ExportPolicyInfo.Name)
		d.Set("size", volume.Size.Size)
		d.Set("unit", volume.Size.Unit)
		d.Set("working_environment_id", weInfo.PublicID)
		d.Set("name", volume.Name)
		d.Set("svm_name", volume.SvmName)
		d.Set("enable_deduplication", volume.EnableDeduplication)
		d.Set("enable_compression", volume.EnableCompression)
		d.Set("tiering_policy", volume.TieringPolicy)
		d.Set("snapshot_policy_name", volume.SnapshotPolicyName)
		d.Set("capacity_tier", volume.CapacityTier)
	}

	return nil

}

func resourceCVOVolumeDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("Deleting volume: %s", d.Get("name").(string))
	client := meta.(*Client)
	clientID := d.Get("client_id").(string)

	volume := volumeRequest{}

	// Check deployment mode
	isSaas, connectorIP, err := client.checkDeploymentMode(d, clientID)
	if err != nil {
		return err
	}

	var svm string
	if v, ok := d.GetOk("svm_name"); ok {
		svm = v.(string)
	}

	weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
	if err != nil {
		return fmt.Errorf("cannot find working environment")
	}
	volume.WorkingEnvironmentID = weInfo.PublicID
	volume.WorkingEnvironmentType = weInfo.WorkingEnvironmentType

	if svm == "" {
		if weInfo.SvmName != "" {
			svm = weInfo.SvmName
		} else {
			svm = "svm_" + weInfo.Name
		}
	}
	volume.SvmName = svm

	// Remove AVS integration before deleting volume
	if v, ok := d.GetOk("avs_integration"); ok {
		avsConfigs := v.([]interface{})
		if len(avsConfigs) > 0 {
			log.Print("Removing AVS integration before volume deletion")
			avsConfig := avsConfigs[0].(map[string]interface{})
			avsRequest := buildAvsOnVolumeRequest(avsConfig)
			err = client.removeAvsOnVolume(weInfo.PublicID, svm, d.Get("name").(string), avsRequest, clientID, isSaas, connectorIP)
			if err != nil {
				return fmt.Errorf("error removing AVS integration before volume deletion: %s, aborting the request", err)
			}
		}
	}

	volume.WorkingEnvironmentType = weInfo.WorkingEnvironmentType
	volume.Name = d.Get("name").(string)

	err = client.deleteVolume(volume, clientID, isSaas, connectorIP)
	if err != nil {
		log.Print("Error deleting volume")
		return err
	}
	return nil
}

func resourceCVOVolumeExists(d *schema.ResourceData, meta interface{}) (bool, error) {
	log.Printf("Checking existence of volume: %s", d.Get("name").(string))
	client := meta.(*Client)
	clientID := d.Get("client_id").(string)

	volume := volumeRequest{}

	// Check deployment mode
	isSaas, connectorIP, err := client.checkDeploymentMode(d, clientID)
	if err != nil {
		return false, err
	}

	volume.Name = d.Get("name").(string)
	volume.ID = d.Id()

	weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
	if err != nil {
		return false, fmt.Errorf("cannot find working environment")
	}
	volume.WorkingEnvironmentID = weInfo.PublicID
	volume.WorkingEnvironmentType = weInfo.WorkingEnvironmentType

	importing := false
	if strings.Contains(d.Id(), ",") {
		importing = true
	}
	if d.Id() != "" && !importing {
		res, err := client.getVolumeByID(volume, clientID, isSaas, connectorIP)
		if err != nil {
			log.Print("Error reading volume")
			return false, err
		}
		if res.ID != d.Id() {
			d.SetId("")
			return false, nil
		}
	} else {
		res, err := client.getVolume(volume, clientID, isSaas, connectorIP)
		if err != nil {
			log.Print("Error reading volume")
			return false, err
		}
		volFound := false
		for _, vol := range res {
			if vol.Name == d.Get("name") {
				volFound = true
				break
			}
		}
		if !volFound {
			d.SetId("")
			return false, nil
		}
	}

	return true, nil
}

func resourceCVOVolumeUpdate(d *schema.ResourceData, meta interface{}) error {
	log.Printf("Updating volume: %s", d.Get("name").(string))
	client := meta.(*Client)
	clientID := d.Get("client_id").(string)

	volume := volumeRequest{}
	var svm string

	// Check deployment mode
	isSaas, connectorIP, err := client.checkDeploymentMode(d, clientID)
	if err != nil {
		return err
	}

	// Handle AVS integration changes
	if d.HasChange("avs_integration") {
		log.Print("AVS integration has changed")
		old, new := d.GetChange("avs_integration")
		oldConfigs := old.([]interface{})
		newConfigs := new.([]interface{})

		// Check if this is a modification (both old and new exist)
		if len(oldConfigs) > 0 && len(newConfigs) > 0 {
			return fmt.Errorf("AVS integration modification is not supported. Please remove the existing AVS integration and add a new one")
		}

		// Get working environment details
		weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
		if err != nil {
			return fmt.Errorf("cannot find working environment")
		}

		if v, ok := d.GetOk("svm_name"); ok {
			svm = v.(string)
		} else {
			svm = weInfo.SvmName
		}

		// Handle removal
		if len(oldConfigs) > 0 && len(newConfigs) == 0 {
			log.Print("Removing AVS integration")
			avsConfig := oldConfigs[0].(map[string]interface{})
			avsRequest := buildAvsOnVolumeRequest(avsConfig)
			err = client.removeAvsOnVolume(weInfo.PublicID, svm, d.Get("name").(string), avsRequest, clientID, isSaas, connectorIP)
			if err != nil {
				return err
			}
		}

		// Handle addition
		if len(oldConfigs) == 0 && len(newConfigs) > 0 {
			log.Print("Adding AVS integration")
			avsConfig := newConfigs[0].(map[string]interface{})
			avsRequest := buildAvsOnVolumeRequest(avsConfig)
			err = client.setupAvsOnVolume(weInfo.PublicID, svm, d.Get("name").(string), avsRequest, clientID, isSaas, connectorIP)
			if err != nil {
				return err
			}
		}

		// If only AVS integration changed, return early without calling updateVolume
		if !d.HasChange("export_policy_ip") && !d.HasChange("export_policy_nfs_version") &&
			!d.HasChange("export_policy_rule_super_user") && !d.HasChange("export_policy_rule_access_control") &&
			!d.HasChange("permission") && !d.HasChange("users") && !d.HasChange("snapshot_policy_name") &&
			!d.HasChange("tiering_policy") && !d.HasChange("comment") && !d.HasChange("sync_avs_hosts") {
			return resourceCVOVolumeRead(d, meta)
		}
	}

	// Handle sync AVS hosts changes (separate from avs_integration)
	// Sync is a fire-and-forget operation: trigger on add/modify, no-op on removal
	if d.HasChange("sync_avs_hosts") {
		_, new := d.GetChange("sync_avs_hosts")
		newConfigs := new.([]interface{})

		if len(newConfigs) > 0 {
			log.Print("Triggering sync AVS hosts")
			weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
			if err != nil {
				return fmt.Errorf("cannot find working environment")
			}

			if v, ok := d.GetOk("svm_name"); ok {
				svm = v.(string)
			} else {
				svm = weInfo.SvmName
			}

			syncConfig := newConfigs[0].(map[string]interface{})
			syncRequest := syncAvsHostsRequest{
				PrivateCloudName: syncConfig["private_cloud_name"].(string),
				ResourceGroup:    syncConfig["resource_group"].(string),
				ClusterName:      syncConfig["cluster_name"].(string),
			}
			err = client.syncAvsHosts(weInfo.PublicID, svm, d.Get("name").(string), syncRequest, clientID, isSaas, connectorIP)
			if err != nil {
				return fmt.Errorf("error syncing AVS hosts: %s", err)
			}
		}

		// If only sync_avs_hosts changed, return early without calling updateVolume
		if !d.HasChange("avs_integration") && !d.HasChange("export_policy_ip") && !d.HasChange("export_policy_nfs_version") &&
			!d.HasChange("export_policy_rule_super_user") && !d.HasChange("export_policy_rule_access_control") &&
			!d.HasChange("permission") && !d.HasChange("users") && !d.HasChange("snapshot_policy_name") &&
			!d.HasChange("tiering_policy") && !d.HasChange("comment") {
			return resourceCVOVolumeRead(d, meta)
		}
	}

	volume.Name = d.Get("name").(string)
	if d.HasChange("export_policy_ip") || d.HasChange("export_policy_nfs_version") || d.HasChange("export_policy_rule_super_user") || d.HasChange("export_policy_rule_access_control") {
		var exportPolicyTypeOK, exportPolicyIPOK, exportPolicyNfsVersionOK, exportPolicyRuleAccessControlOK, exportPolicyRuleSuperUserOK bool
		if v, ok := d.GetOk("export_policy_name"); ok {
			volume.ExportPolicyInfo.Name = v.(string)
		}
		if v, ok := d.GetOk("export_policy_nfs_version"); ok {
			nfsVersions := make([]string, 0, v.(*schema.Set).Len())
			for _, x := range v.(*schema.Set).List() {
				nfsVersions = append(nfsVersions, x.(string))
			}
			volume.ExportPolicyInfo.NfsVersion = nfsVersions
			exportPolicyNfsVersionOK = true
		}
		if v, ok := d.GetOk("export_policy_type"); ok {
			volume.ExportPolicyInfo.PolicyType = v.(string)
			exportPolicyTypeOK = true
		}
		if v, ok := d.GetOk("export_policy_ip"); ok {
			ips := make([]string, 0, len(v.([]interface{})))
			for _, x := range v.([]interface{}) {
				ips = append(ips, x.(string))
			}
			volume.ExportPolicyInfo.Ips = ips
			exportPolicyIPOK = true
		}
		if _, ok := d.GetOkExists("export_policy_rule_super_user"); ok {
			exportPolicyRuleSuperUserOK = true
		}
		if _, ok := d.GetOk("export_policy_rule_access_control"); ok {
			exportPolicyRuleAccessControlOK = true
		}
		// example of export policy info for update.
		// "exportPolicyInfo": {
		// 	"ips": [
		// 	  "0.0.0.0",
		// 	  "0.0.0.1"
		// 	],
		// 	"nfsVersion": [
		// 	  "nfs4",
		// 	  "nfs3"
		// 	],
		// 	"policyType": "custom",
		// 	"rules": [
		// 	  {
		// 		"nfsVersion": [
		// 		  "nfs4",
		// 		  "nfs3"
		// 		],
		// 		"superuser": false,
		// 		"ruleAccessControl": "readonly",
		// 		"ips": [
		// 		  "10.0.0.0"
		// 		],
		// 		"index": 1
		// 	  },
		// 	  {
		// 		"nfsVersion": [
		// 		  "nfs4",
		// 		  "nfs3"
		// 		],
		// 		"superuser": false,
		// 		"ruleAccessControl": "readonly",
		// 		"ips": [
		// 		  "10.0.0.1"
		// 		],
		// 		"index": 2
		// 	  }
		// 	]
		//   }
		if !exportPolicyTypeOK || !exportPolicyIPOK || !exportPolicyNfsVersionOK || !exportPolicyRuleAccessControlOK || !exportPolicyRuleSuperUserOK {
			return fmt.Errorf("export_policy_type, export_policy_ip, export_policy_nfs_version, export_policy_rule_access_control and export_policy_rule_super_user are required for export policy")
		}

		rules := make([]ExportPolicyRule, len(volume.ExportPolicyInfo.Ips))
		for i, x := range volume.ExportPolicyInfo.Ips {
			rules[i] = ExportPolicyRule{}
			eachRule := make([]string, 1)
			eachRule[0] = x
			rules[i].Ips = eachRule
			rules[i].NfsVersion = volume.ExportPolicyInfo.NfsVersion
			rules[i].SuperUser = d.Get("export_policy_rule_super_user").(bool)
			rules[i].RuleAccessControl = d.Get("export_policy_rule_access_control").(string)
			rules[i].Index = int32(i + 1)
		}
		volume.ExportPolicyInfo.Rules = rules

	}

	if v, ok := d.GetOk("svm_name"); ok {
		svm = v.(string)
	}
	weInfo, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
	if err != nil {
		return fmt.Errorf("cannot find working environment")
	}
	volume.WorkingEnvironmentID = weInfo.PublicID
	volume.WorkingEnvironmentType = weInfo.WorkingEnvironmentType
	if svm == "" {
		svm = weInfo.SvmName
	}
	volume.SvmName = svm

	if d.HasChange("export_policy_name") {
		volume.ExportPolicyInfo.Name = d.Get("export_policy_name").(string)
	}
	// set values on export policy nfs version only when export policy nfs version is changed
	if d.HasChange("export_policy_nfs_version") {
		if v, ok := d.GetOk("export_policy_nfs_version"); ok {
			nfs := make([]string, 0, v.(*schema.Set).Len())
			for _, x := range v.(*schema.Set).List() {
				nfs = append(nfs, x.(string))
			}
			volume.ExportPolicyInfo.NfsVersion = nfs
		}
	}
	if d.HasChange("permission") || d.HasChange("users") {
		volume.ShareInfoUpdate.ShareName = d.Get("share_name").(string)
		volume.ShareInfoUpdate.AccessControlList = make([]accessControlList, 1)
		volume.ShareInfoUpdate.AccessControlList[0].Permission = d.Get("permission").(string)
		users := make([]string, 0, d.Get("users").(*schema.Set).Len())
		for _, x := range d.Get("users").(*schema.Set).List() {
			users = append(users, x.(string))
		}
		volume.ShareInfoUpdate.AccessControlList[0].Users = users
	}
	if d.HasChange("snapshot_policy_name") {
		volume.SnapshotPolicyName = d.Get("snapshot_policy_name").(string)
	}
	if d.HasChange("tiering_policy") {
		volume.TieringPolicy = d.Get("tiering_policy").(string)
	}

	if d.HasChange("comment") {
		volume.Comment = d.Get("comment").(string)
	}
	log.Printf("###Updating volume: %#v", volume)
	err = client.updateVolume(volume, clientID, isSaas, connectorIP)
	if err != nil {
		log.Print("Error updating volume")
		return err
	}

	// add sleep to wait for the volume to be updated NOC-37737
	time.Sleep(3 * time.Minute)
	return resourceCVOVolumeRead(d, meta)
}

func resourceVolumeImport(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	parts := strings.Split(d.Id(), ",")
	if parts[0] != "Standard" && parts[0] != "Restricted" {
		return []*schema.ResourceData{}, fmt.Errorf("wrong option for deployment_mode: %s, options for deployment_mode are 'Standard' and 'Restricted'", parts[0])
	}

	if parts[0] == "Standard" && len(parts) != 4 {
		return []*schema.ResourceData{}, fmt.Errorf("wrong format of resource: %s. Please input in the format 'deployment_mode,client_id,working_environment_name,name'", d.Id())
	}

	if parts[0] == "Restricted" && len(parts) != 6 {
		return []*schema.ResourceData{}, fmt.Errorf("wrong format of resource: %s. Please input in the format 'deployment_mode,client_id,working_environment_name,name,tenant_id,connector_ip'", d.Id())
	}

	d.Set("deployment_mode", parts[0])
	d.Set("client_id", parts[1])
	d.Set("working_environment_name", parts[2])
	d.Set("name", parts[3])
	if parts[0] == "Restricted" {
		d.Set("tenant_id", parts[4])
		d.Set("connector_ip", parts[5])
	}

	return []*schema.ResourceData{d}, nil

}

func resourceVolumeCustomizeDiff(diff *schema.ResourceDiff, v interface{}) error {
	// Check if AVS integration is being modified (not added or removed, but changed)
	if diff.HasChange("avs_integration") {
		old, new := diff.GetChange("avs_integration")
		oldList := old.([]interface{})
		newList := new.([]interface{})

		// If both old and new exist, it's a modification attempt
		if len(oldList) > 0 && len(newList) > 0 {
			return fmt.Errorf("AVS integration modification is not supported. Please remove the existing AVS integration first, then add a new one")
		}
	}

	// Check supported modification: Use volume name as an indication to know if this is a creation or modification
	if !(diff.HasChange("name")) {
		changeableParams := []string{"volume_protocol", "export_policy_type", "export_policy_ip",
			"export_policy_name", "export_policy_nfs_version", "share_name", "permission", "users",
			"tiering_policy", "snapshot_policy_name", "export_policy_rule_access_control",
			"export_policy_rule_super_user", "comment", "deployment_mode", "connector_ip", "tenant_id",
			"avs_integration", "sync_avs_hosts"}
		changedKeys := diff.GetChangedKeysPrefix("")
		for _, key := range changedKeys {
			found := false
			for _, changeable := range changeableParams {
				// For nested attributes (e.g., avs_integration.0.field), check if key starts with the param
				// Otherwise use contains for regular params
				if strings.HasPrefix(key, changeable+".") || strings.Contains(key, changeable) {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%s parameter is not allowed to be modified", key)
			}
		}
	}

	if diff.HasChange("volume_protocol") {
		currentVolumeType, expectVolumeType := diff.GetChange("volume_protocol")
		if currentVolumeType.(string) == "" {
			if expectVolumeType.(string) == "nfs" {
				if _, ok := diff.GetOk("export_policy_type"); !ok {
					return fmt.Errorf("export_policy_type is required when volume type is nfs")
				}
				if _, ok := diff.GetOk("export_policy_ip"); !ok {
					return fmt.Errorf("export_policy_ip is required when volume type is nfs")
				}
				if _, ok := diff.GetOk("export_policy_nfs_version"); !ok {
					return fmt.Errorf("export_policy_nfs_version is required when volume type is nfs")
				}
			} else if expectVolumeType.(string) == "cifs" {
				if _, ok := diff.GetOk("share_name"); !ok {
					return fmt.Errorf("share_name is required when volume type is cifs")
				}
				if _, ok := diff.GetOk("permission"); !ok {
					return fmt.Errorf("permission is required when volume type is cifs")
				}
				if _, ok := diff.GetOk("users"); !ok {
					return fmt.Errorf("users is required when volume type is cifs")
				}
			} else if expectVolumeType.(string) == "iscsi" {
				if _, ok := diff.GetOk("igroups"); !ok {
					return fmt.Errorf("igroups is required when volume type is iscsi")
				}
				if _, ok := diff.GetOk("os_name"); !ok {
					return fmt.Errorf("os_name is required when volume type is iscsi")
				}
			}
		} else {
			return fmt.Errorf("volume type can not be changed")
		}
	}
	providerVolumeType := diff.Get("provider_volume_type")
	if _, ok := diff.GetOk("iops"); !ok && (providerVolumeType == "io1" || providerVolumeType == "gp3") {
		return fmt.Errorf("iops is required when provider_volume_type is io1 or gp3")
	}
	if _, ok := diff.GetOk("throughput"); !ok && providerVolumeType == "gp3" {
		return fmt.Errorf("throughput is required when provider_volume_type is gp3")
	}
	capacityTier := diff.Get("capacity_tier")
	if _, ok := diff.GetOk("tiering_policy"); !ok && capacityTier == "S3" {
		return fmt.Errorf("tiering policy is required when capacity tier is S3")
	}
	return nil
}

func createIscsiVolumeHelper(d *schema.ResourceData, meta interface{}, isSaas bool, connectorIP string) (bool, bool, error) {
	client := meta.(*Client)
	clientID := d.Get("client_id").(string)
	igroup := igroup{}

	var workingEnvironmentType string
	var workingEnvironmentID string
	var isNewIgroup bool
	var isNewInitiator bool
	var svm string
	if v, ok := d.GetOk("igroup_name"); ok {
		igroup.IgroupName = v.(string)
	}

	workingEnvDetail, err := client.getWorkingEnvironmentDetail(d, clientID, isSaas, connectorIP)
	if err != nil {
		return false, false, fmt.Errorf("cannot find working environment")
	}
	igroup.WorkingEnvironmentID = workingEnvDetail.PublicID
	workingEnvironmentID = workingEnvDetail.PublicID
	workingEnvironmentType = workingEnvDetail.WorkingEnvironmentType
	// Use svm_name from resource config when provided (e.g. custom SVM); otherwise default to WE SVM
	if v, ok := d.GetOk("svm_name"); ok {
		svm = v.(string)
	}
	if svm == "" {
		if workingEnvDetail.SvmName != "" {
			svm = workingEnvDetail.SvmName
		} else {
			svm = "svm_" + workingEnvDetail.Name
		}
	}
	igroup.SvmName = svm

	igroup.WorkingEnvironmentType = workingEnvironmentType
	res, err := client.getIgroups(igroup, clientID, isSaas, connectorIP)
	if err != nil {
		log.Print("Error reading igroups")
		return false, false, err
	}
	for _, expectIg := range d.Get("igroups").(*schema.Set).List() {
		findIgroup := false
		for _, currentIg := range res {
			if currentIg.IgroupName == expectIg.(string) && isNewIgroup {
				return false, false, fmt.Errorf("igroups can not contain both existed and new igroup")
			}
			if currentIg.IgroupName == expectIg.(string) {
				findIgroup = true
				break
			}
		}
		if !findIgroup {
			isNewIgroup = true
		}
	}
	if isNewIgroup && workingEnvironmentType != "ON_PREM" {
		var initiators []initiator
		if v, ok := d.GetOk("initiator"); ok {
			initiators = expandInitiator(v.(*schema.Set))
		}
		getAll := initiator{}
		getAll.WorkingEnvironmentID = workingEnvironmentID
		getAll.WorkingEnvironmentType = workingEnvironmentType
		res, err := client.getInitiator(getAll, clientID, isSaas, connectorIP)
		if err != nil {
			return false, false, err
		}
		// Check initiators does not contain both existed and new initiator.
		for _, expectIni := range initiators {
			findInitiator := false
			for _, currentIni := range res {
				if expectIni.Iqn == currentIni.Iqn && isNewInitiator {
					return false, false, fmt.Errorf("initiators can not contain both existed and new initiator")
				}
				if expectIni.Iqn == currentIni.Iqn {
					findInitiator = true
					break
				}
			}
			if !findInitiator {
				isNewInitiator = true
			}
		}
		if isNewInitiator {
			for _, expectIni := range initiators {
				expectIni.WorkingEnvironmentID = workingEnvironmentID
				expectIni.WorkingEnvironmentType = workingEnvironmentType
				expectIni.SvmName = svm
				client.createInitiator(expectIni, clientID, isSaas, connectorIP)
			}
		}
	}
	return isNewIgroup, isNewInitiator, nil
}

func expandInitiator(set *schema.Set) []initiator {
	var initiators []initiator
	for _, v := range set.List() {
		initiator := initiator{}
		ini := v.(map[string]interface{})
		initiator.AliasName = ini["alias"].(string)
		initiator.Iqn = ini["iqn"].(string)
		initiators = append(initiators, initiator)
	}
	return initiators
}

func buildAvsOnVolumeRequest(avsConfig map[string]interface{}) avsOnVolumeRequest {
	return avsOnVolumeRequest{
		PrivateCloudName: avsConfig["private_cloud_name"].(string),
		ResourceGroup:    avsConfig["resource_group"].(string),
		ClusterName:      avsConfig["cluster_name"].(string),
		DatastoreName:    avsConfig["datastore_name"].(string),
		DatastoreSize: size{
			Size: avsConfig["datastore_size_capacity"].(float64),
			Unit: avsConfig["datastore_size_unit"].(string),
		},
	}
}
