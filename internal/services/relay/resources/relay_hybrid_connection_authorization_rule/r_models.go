package relay_hybrid_connection_authorization_rule

type RelayHybridConnectionAuthorizationRuleResourceModel struct {
	Name                      string `tfschema:"name"`
	ResourceGroupName         string `tfschema:"resource_group_name"`
	NamespaceName             string `tfschema:"namespace_name"`
	HybridConnectionName      string `tfschema:"hybrid_connection_name"`
	Listen                    bool   `tfschema:"listen"`
	Manage                    bool   `tfschema:"manage"`
	Send                      bool   `tfschema:"send"`
	PrimaryConnectionString   string `tfschema:"primary_connection_string"`
	PrimaryKey                string `tfschema:"primary_key"`
	SecondaryConnectionString string `tfschema:"secondary_connection_string"`
	SecondaryKey              string `tfschema:"secondary_key"`
}

func (r Resource) ModelObject() any {
	return &RelayHybridConnectionAuthorizationRuleResourceModel{}
}
