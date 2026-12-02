// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	zerotrustaccessaicontrolsmcpportal "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessaicontrolsmcpportal"
	zerotrustaccessaicontrolsmcpserver "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessaicontrolsmcpserver"
	zerotrustaccessapplication "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessapplication"
	zerotrustaccesscustompage "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccesscustompage"
	zerotrustaccessgroup "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessgroup"
	zerotrustaccessidentityprovider "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessidentityprovider"
	zerotrustaccessinfrastructuretarget "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessinfrastructuretarget"
	zerotrustaccesskeyconfiguration "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccesskeyconfiguration"
	zerotrustaccessmtlscertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessmtlscertificate"
	zerotrustaccessmtlshostnamesettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessmtlshostnamesettings"
	zerotrustaccesspolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccesspolicy"
	zerotrustaccessservicetoken "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessservicetoken"
	zerotrustaccessshortlivedcertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccessshortlivedcertificate"
	zerotrustaccesstag "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/access/zerotrustaccesstag"
	apishield "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/apishield"
	apishielddiscoveryoperation "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/apishielddiscoveryoperation"
	apishieldoperation "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/apishieldoperation"
	apishieldoperationschemavalidationsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/apishieldoperationschemavalidationsettings"
	apishieldschema "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/apishieldschema"
	apishieldschemavalidationsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/apishieldschemavalidationsettings"
	schemavalidationoperationsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/schemavalidationoperationsettings"
	schemavalidationschemas "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/schemavalidationschemas"
	schemavalidationsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/schemavalidationsettings"
	tokenvalidationconfig "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/tokenvalidationconfig"
	tokenvalidationrules "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/apishield/tokenvalidationrules"
	zerotrustcasbfindingtype "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcasbfindingtype"
	zerotrustcasbintegration "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcasbintegration"
	zerotrustcasbpolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcasbpolicy"
	zerotrustcasbwebhook "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcasbwebhook"
	zerotrustcwsbasicauthcredential "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsbasicauthcredential"
	zerotrustcwsbasicauthsecret "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsbasicauthsecret"
	zerotrustcwsdeployment "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsdeployment"
	zerotrustcwsdomainacl "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsdomainacl"
	zerotrustcwspolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwspolicy"
	zerotrustcwspolicyset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwspolicyset"
	zerotrustcwsregometadata "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsregometadata"
	zerotrustcwsregomodule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsregomodule"
	zerotrustcwstenantstructure "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwstenantstructure"
	zerotrustcwstenantstructurenode "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwstenantstructurenode"
	zerotrustcwsworkload "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/casb/zerotrustcwsworkload"
	zerotrustdevicecustomprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicecustomprofile"
	zerotrustdevicecustomprofilelocaldomainfallback "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicecustomprofilelocaldomainfallback"
	zerotrustdevicedefaultprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicedefaultprofile"
	zerotrustdevicedefaultprofilecertificates "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicedefaultprofilecertificates"
	zerotrustdevicedefaultprofilelocaldomainfallback "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicedefaultprofilelocaldomainfallback"
	zerotrustdevicedeploymentgroups "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicedeploymentgroups"
	zerotrustdeviceipprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdeviceipprofile"
	zerotrustdevicemanagednetworks "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicemanagednetworks"
	zerotrustdevicepostureintegration "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicepostureintegration"
	zerotrustdeviceposturerule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdeviceposturerule"
	zerotrustdevicesettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicesettings"
	zerotrustdevicesubnet "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/devices/zerotrustdevicesubnet"
	zerotrustdexrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dex/zerotrustdexrule"
	zerotrustdextest "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dex/zerotrustdextest"
	zerotrustdlpcustomentry "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpcustomentry"
	zerotrustdlpcustomprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpcustomprofile"
	zerotrustdlpdataclass "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpdataclass"
	zerotrustdlpdataset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpdataset"
	zerotrustdlpdatatag "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpdatatag"
	zerotrustdlpdatatagcategory "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpdatatagcategory"
	zerotrustdlpentry "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpentry"
	zerotrustdlpintegrationentry "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpintegrationentry"
	zerotrustdlppredefinedentry "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlppredefinedentry"
	zerotrustdlppredefinedprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlppredefinedprofile"
	zerotrustdlpproximityvalidator "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpproximityvalidator"
	zerotrustdlpsensitivitygroup "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpsensitivitygroup"
	zerotrustdlpsensitivitylevel "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpsensitivitylevel"
	zerotrustdlpsensitivitylevelorder "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpsensitivitylevelorder"
	zerotrustdlpsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dlp/zerotrustdlpsettings"
	dnsfirewall "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnsfirewall"
	dnsrecord "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnsrecord"
	dnszonetransfersacl "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnszonetransfersacl"
	dnszonetransfersincoming "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnszonetransfersincoming"
	dnszonetransfersoutgoing "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnszonetransfersoutgoing"
	dnszonetransferspeer "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnszonetransferspeer"
	dnszonetransferstsig "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/dnszonetransferstsig"
	zonednssec "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/zonednssec"
	zonednssettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/zonednssettings"
	zonehold "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/dns/zonehold"
	emailroutingaddress "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailroutingaddress"
	emailroutingcatchall "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailroutingcatchall"
	emailroutingdns "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailroutingdns"
	emailroutingrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailroutingrule"
	emailroutingsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailroutingsettings"
	emailsecurityallowpolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailsecurityallowpolicy"
	emailsecurityblocksender "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailsecurityblocksender"
	emailsecuritydomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailsecuritydomain"
	emailsecurityimpersonationregistry "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailsecurityimpersonationregistry"
	emailsecuritytrusteddomains "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailsecuritytrusteddomains"
	emailsendingsubdomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/email/emailsendingsubdomain"
	zerotrustdnslocation "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustdnslocation"
	zerotrustgatewaycertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustgatewaycertificate"
	zerotrustgatewaylogging "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustgatewaylogging"
	zerotrustgatewaypacfile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustgatewaypacfile"
	zerotrustgatewaypolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustgatewaypolicy"
	zerotrustgatewayproxyendpoint "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustgatewayproxyendpoint"
	zerotrustgatewaysettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustgatewaysettings"
	zerotrustlist "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustlist"
	zerotrustresourcelibraryapplication "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustresourcelibraryapplication"
	zerotrustriskbehavior "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustriskbehavior"
	zerotrustriskscoringintegration "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/gateway/zerotrustriskscoringintegration"
	account "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/account"
	accountdnssettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/accountdnssettings"
	accountdnssettingsinternalview "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/accountdnssettingsinternalview"
	accountmember "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/accountmember"
	accountsubscription "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/accountsubscription"
	accounttoken "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/accounttoken"
	apitoken "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/apitoken"
	oauthclient "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/oauthclient"
	organization "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/organization"
	organizationprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/organizationprofile"
	share "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/share"
	sharerecipient "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/sharerecipient"
	shareresource "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/shareresource"
	ssoconnector "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/ssoconnector"
	user "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/user"
	useragentblockingrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/useragentblockingrule"
	usergroup "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/usergroup"
	usergroupmembers "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/iam/usergroupmembers"
	cloudforceonerequest "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/cloudforceonerequest"
	cloudforceonerequestasset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/cloudforceonerequestasset"
	cloudforceonerequestmessage "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/cloudforceonerequestmessage"
	cloudforceonerequestpriority "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/cloudforceonerequestpriority"
	vulnerabilityscannercredential "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/vulnerabilityscannercredential"
	vulnerabilityscannercredentialset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/vulnerabilityscannercredentialset"
	vulnerabilityscannertargetenvironment "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/intel/vulnerabilityscannertargetenvironment"
	aigateway "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/aigateway"
	aigatewaydynamicrouting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/aigatewaydynamicrouting"
	aisearchinstance "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/aisearchinstance"
	aisearchnamespace "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/aisearchnamespace"
	aisearchtoken "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/aisearchtoken"
	callssfuapp "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/callssfuapp"
	callsturnapp "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/callsturnapp"
	image "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/image"
	imagevariant "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/imagevariant"
	moqrelay "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/moqrelay"
	stream "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/stream"
	streamaudiotrack "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamaudiotrack"
	streamcaptionlanguage "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamcaptionlanguage"
	streamdownload "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamdownload"
	streamkey "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamkey"
	streamliveinput "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamliveinput"
	streamwatermark "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamwatermark"
	streamwebhook "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/media/streamwebhook"
	addressmap "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/addressmap"
	byoipprefix "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/byoipprefix"
	connectivitydirectoryservice "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/connectivitydirectoryservice"
	dlsprefixbinding "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/dlsprefixbinding"
	magicnetworkmonitoringconfiguration "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magicnetworkmonitoringconfiguration"
	magicnetworkmonitoringrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magicnetworkmonitoringrule"
	magictransitcf1site "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magictransitcf1site"
	magictransitconnector "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magictransitconnector"
	magictransitsite "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magictransitsite"
	magictransitsiteacl "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magictransitsiteacl"
	magictransitsitelan "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magictransitsitelan"
	magictransitsitewan "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magictransitsitewan"
	magicwanbgpfilterprofile "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magicwanbgpfilterprofile"
	magicwangretunnel "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magicwangretunnel"
	magicwanipsectunnel "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magicwanipsectunnel"
	magicwanstaticroute "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/network/magicwanstaticroute"
	logexplorerdataset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/logexplorerdataset"
	logpullretention "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/logpullretention"
	logpushjob "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/logpushjob"
	logpushownershipchallenge "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/logpushownershipchallenge"
	notificationpolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/notificationpolicy"
	notificationpolicywebhooks "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/notificationpolicywebhooks"
	webanalyticsrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/webanalyticsrule"
	webanalyticssite "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/observability/webanalyticssite"
	pagesdomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/pages/pagesdomain"
	pagesproject "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/pages/pagesproject"
	argosmartrouting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/argosmartrouting"
	argotieredcaching "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/argotieredcaching"
	cloudconnectorrules "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/cloudconnectorrules"
	custompageasset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/custompageasset"
	custompages "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/custompages"
	googletaggateway "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/googletaggateway"
	managedtransforms "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/managedtransforms"
	monetizationrules "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/monetizationrules"
	nelsetting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/nelsetting"
	observatoryscheduledtest "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/observatoryscheduledtest"
	origincloudregion "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/origincloudregion"
	pagerule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/pagerule"
	precursor "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/precursor"
	regionalhostname "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/regionalhostname"
	regionaltieredcache "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/regionaltieredcache"
	spectrumapplication "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/spectrumapplication"
	tieredcache "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/tieredcache"
	urlnormalizationsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/urlnormalizationsettings"
	web3hostname "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/web3hostname"
	zonecachereserve "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/zonecachereserve"
	zonecachevariants "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/zonecachevariants"
	zonesetting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/zonesetting"
	zonetracing "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/zonetracing"
	zonetracingrules "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/performance/zonetracingrules"
	providerconfig "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/providerconfig"
	accessrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/accessrule"
	aisecurity "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/aisecurity"
	aisecuritycustomtopics "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/aisecuritycustomtopics"
	botmanagement "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/botmanagement"
	contentscanning "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/contentscanning"
	contentscanningexpression "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/contentscanningexpression"
	fieldextractor "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/fieldextractor"
	filter "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/filter"
	firewallrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/firewallrule"
	leakedcredentialcheck "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/leakedcredentialcheck"
	leakedcredentialcheckrule "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/leakedcredentialcheckrule"
	pageshieldpolicy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/pageshieldpolicy"
	ratelimit "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/ratelimit"
	rulelist "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/rulelist"
	rulelistitem "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/rulelistitem"
	ruleset "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/ruleset"
	turnstilewidget "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/turnstilewidget"
	zonelockdown "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/security/zonelockdown"
	d1database "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/d1database"
	hyperdriveconfig "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/hyperdriveconfig"
	pipeline "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/pipeline"
	pipelinesink "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/pipelinesink"
	pipelinestream "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/pipelinestream"
	queue "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/queue"
	queueconsumer "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/queueconsumer"
	r2bucket "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2bucket"
	r2bucketcors "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2bucketcors"
	r2bucketeventnotification "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2bucketeventnotification"
	r2bucketlifecycle "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2bucketlifecycle"
	r2bucketlock "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2bucketlock"
	r2bucketsippy "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2bucketsippy"
	r2customdomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2customdomain"
	r2datacatalog "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2datacatalog"
	r2manageddomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/storage/r2manageddomain"
	authenticatedoriginpulls "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/authenticatedoriginpulls"
	authenticatedoriginpullscertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/authenticatedoriginpullscertificate"
	authenticatedoriginpullshostnamecertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/authenticatedoriginpullshostnamecertificate"
	authenticatedoriginpullssettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/authenticatedoriginpullssettings"
	certificateauthoritieshostnameassociations "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/certificateauthoritieshostnameassociations"
	certificatepack "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/certificatepack"
	clientcertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/clientcertificate"
	ctalerting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/ctalerting"
	customcsr "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/customcsr"
	customhostname "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/customhostname"
	customhostnamefallbackorigin "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/customhostnamefallbackorigin"
	customorigintruststore "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/customorigintruststore"
	customssl "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/customssl"
	hostnametlssetting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/hostnametlssetting"
	keylesscertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/keylesscertificate"
	mtlscertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/mtlscertificate"
	origincacertificate "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/origincacertificate"
	origintlscompliancemodes "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/origintlscompliancemodes"
	totaltls "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/totaltls"
	universalsslsetting "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/universalsslsetting"
	zoneautoorigintlskex "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tls/zoneautoorigintlskex"
	healthcheck "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/healthcheck"
	loadbalancer "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/loadbalancer"
	loadbalancermonitor "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/loadbalancermonitor"
	loadbalancermonitorgroup "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/loadbalancermonitorgroup"
	loadbalancerpool "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/loadbalancerpool"
	waitingroom "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/waitingroom"
	waitingroomevent "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/waitingroomevent"
	waitingroomrules "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/waitingroomrules"
	waitingroomsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/traffic/waitingroomsettings"
	zerotrustconnectivitysettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrustconnectivitysettings"
	zerotrustnetworkhostnameroute "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrustnetworkhostnameroute"
	zerotrusttunnelcloudflared "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrusttunnelcloudflared"
	zerotrusttunnelcloudflaredconfig "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrusttunnelcloudflaredconfig"
	zerotrusttunnelcloudflaredroute "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrusttunnelcloudflaredroute"
	zerotrusttunnelcloudflaredvirtualnetwork "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrusttunnelcloudflaredvirtualnetwork"
	zerotrusttunnelwarpconnector "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrusttunnelwarpconnector"
	zerotrusttunnelwarpconnectorconfig "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/tunnel/zerotrusttunnelwarpconnectorconfig"
	flagshipapp "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/flagshipapp"
	flagshipflag "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/flagshipflag"
	secretsstore "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/secretsstore"
	secretsstoresecret "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/secretsstoresecret"
	snippet "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/snippet"
	snippetrules "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/snippetrules"
	snippets "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/snippets"
	worker "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/worker"
	workerscrontrigger "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workerscrontrigger"
	workerscustomdomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workerscustomdomain"
	workersdeployment "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workersdeployment"
	workersforplatformsdispatchnamespace "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workersforplatformsdispatchnamespace"
	workerskv "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workerskv"
	workerskvnamespace "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workerskvnamespace"
	workersroute "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workersroute"
	workersscript "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workersscript"
	workersscriptsubdomain "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workersscriptsubdomain"
	workerversion "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workerversion"
	workflow "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/workers/workflow"
	zerotrustorganization "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/zerotrust/zerotrustorganization"
	zerotrustorganizationtrustsettings "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/zerotrust/zerotrustorganizationtrustsettings"
	zone "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/zone/zone"
	zonesubscription "github.com/samr037/crossplane-cloudflare-demo/provider/internal/controller/namespaced/zone/zonesubscription"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		zerotrustaccessaicontrolsmcpportal.Setup,
		zerotrustaccessaicontrolsmcpserver.Setup,
		zerotrustaccessapplication.Setup,
		zerotrustaccesscustompage.Setup,
		zerotrustaccessgroup.Setup,
		zerotrustaccessidentityprovider.Setup,
		zerotrustaccessinfrastructuretarget.Setup,
		zerotrustaccesskeyconfiguration.Setup,
		zerotrustaccessmtlscertificate.Setup,
		zerotrustaccessmtlshostnamesettings.Setup,
		zerotrustaccesspolicy.Setup,
		zerotrustaccessservicetoken.Setup,
		zerotrustaccessshortlivedcertificate.Setup,
		zerotrustaccesstag.Setup,
		apishield.Setup,
		apishielddiscoveryoperation.Setup,
		apishieldoperation.Setup,
		apishieldoperationschemavalidationsettings.Setup,
		apishieldschema.Setup,
		apishieldschemavalidationsettings.Setup,
		schemavalidationoperationsettings.Setup,
		schemavalidationschemas.Setup,
		schemavalidationsettings.Setup,
		tokenvalidationconfig.Setup,
		tokenvalidationrules.Setup,
		zerotrustcasbfindingtype.Setup,
		zerotrustcasbintegration.Setup,
		zerotrustcasbpolicy.Setup,
		zerotrustcasbwebhook.Setup,
		zerotrustcwsbasicauthcredential.Setup,
		zerotrustcwsbasicauthsecret.Setup,
		zerotrustcwsdeployment.Setup,
		zerotrustcwsdomainacl.Setup,
		zerotrustcwspolicy.Setup,
		zerotrustcwspolicyset.Setup,
		zerotrustcwsregometadata.Setup,
		zerotrustcwsregomodule.Setup,
		zerotrustcwstenantstructure.Setup,
		zerotrustcwstenantstructurenode.Setup,
		zerotrustcwsworkload.Setup,
		zerotrustdevicecustomprofile.Setup,
		zerotrustdevicecustomprofilelocaldomainfallback.Setup,
		zerotrustdevicedefaultprofile.Setup,
		zerotrustdevicedefaultprofilecertificates.Setup,
		zerotrustdevicedefaultprofilelocaldomainfallback.Setup,
		zerotrustdevicedeploymentgroups.Setup,
		zerotrustdeviceipprofile.Setup,
		zerotrustdevicemanagednetworks.Setup,
		zerotrustdevicepostureintegration.Setup,
		zerotrustdeviceposturerule.Setup,
		zerotrustdevicesettings.Setup,
		zerotrustdevicesubnet.Setup,
		zerotrustdexrule.Setup,
		zerotrustdextest.Setup,
		zerotrustdlpcustomentry.Setup,
		zerotrustdlpcustomprofile.Setup,
		zerotrustdlpdataclass.Setup,
		zerotrustdlpdataset.Setup,
		zerotrustdlpdatatag.Setup,
		zerotrustdlpdatatagcategory.Setup,
		zerotrustdlpentry.Setup,
		zerotrustdlpintegrationentry.Setup,
		zerotrustdlppredefinedentry.Setup,
		zerotrustdlppredefinedprofile.Setup,
		zerotrustdlpproximityvalidator.Setup,
		zerotrustdlpsensitivitygroup.Setup,
		zerotrustdlpsensitivitylevel.Setup,
		zerotrustdlpsensitivitylevelorder.Setup,
		zerotrustdlpsettings.Setup,
		dnsfirewall.Setup,
		dnsrecord.Setup,
		dnszonetransfersacl.Setup,
		dnszonetransfersincoming.Setup,
		dnszonetransfersoutgoing.Setup,
		dnszonetransferspeer.Setup,
		dnszonetransferstsig.Setup,
		zonednssec.Setup,
		zonednssettings.Setup,
		zonehold.Setup,
		emailroutingaddress.Setup,
		emailroutingcatchall.Setup,
		emailroutingdns.Setup,
		emailroutingrule.Setup,
		emailroutingsettings.Setup,
		emailsecurityallowpolicy.Setup,
		emailsecurityblocksender.Setup,
		emailsecuritydomain.Setup,
		emailsecurityimpersonationregistry.Setup,
		emailsecuritytrusteddomains.Setup,
		emailsendingsubdomain.Setup,
		zerotrustdnslocation.Setup,
		zerotrustgatewaycertificate.Setup,
		zerotrustgatewaylogging.Setup,
		zerotrustgatewaypacfile.Setup,
		zerotrustgatewaypolicy.Setup,
		zerotrustgatewayproxyendpoint.Setup,
		zerotrustgatewaysettings.Setup,
		zerotrustlist.Setup,
		zerotrustresourcelibraryapplication.Setup,
		zerotrustriskbehavior.Setup,
		zerotrustriskscoringintegration.Setup,
		account.Setup,
		accountdnssettings.Setup,
		accountdnssettingsinternalview.Setup,
		accountmember.Setup,
		accountsubscription.Setup,
		accounttoken.Setup,
		apitoken.Setup,
		oauthclient.Setup,
		organization.Setup,
		organizationprofile.Setup,
		share.Setup,
		sharerecipient.Setup,
		shareresource.Setup,
		ssoconnector.Setup,
		user.Setup,
		useragentblockingrule.Setup,
		usergroup.Setup,
		usergroupmembers.Setup,
		cloudforceonerequest.Setup,
		cloudforceonerequestasset.Setup,
		cloudforceonerequestmessage.Setup,
		cloudforceonerequestpriority.Setup,
		vulnerabilityscannercredential.Setup,
		vulnerabilityscannercredentialset.Setup,
		vulnerabilityscannertargetenvironment.Setup,
		aigateway.Setup,
		aigatewaydynamicrouting.Setup,
		aisearchinstance.Setup,
		aisearchnamespace.Setup,
		aisearchtoken.Setup,
		callssfuapp.Setup,
		callsturnapp.Setup,
		image.Setup,
		imagevariant.Setup,
		moqrelay.Setup,
		stream.Setup,
		streamaudiotrack.Setup,
		streamcaptionlanguage.Setup,
		streamdownload.Setup,
		streamkey.Setup,
		streamliveinput.Setup,
		streamwatermark.Setup,
		streamwebhook.Setup,
		addressmap.Setup,
		byoipprefix.Setup,
		connectivitydirectoryservice.Setup,
		dlsprefixbinding.Setup,
		magicnetworkmonitoringconfiguration.Setup,
		magicnetworkmonitoringrule.Setup,
		magictransitcf1site.Setup,
		magictransitconnector.Setup,
		magictransitsite.Setup,
		magictransitsiteacl.Setup,
		magictransitsitelan.Setup,
		magictransitsitewan.Setup,
		magicwanbgpfilterprofile.Setup,
		magicwangretunnel.Setup,
		magicwanipsectunnel.Setup,
		magicwanstaticroute.Setup,
		logexplorerdataset.Setup,
		logpullretention.Setup,
		logpushjob.Setup,
		logpushownershipchallenge.Setup,
		notificationpolicy.Setup,
		notificationpolicywebhooks.Setup,
		webanalyticsrule.Setup,
		webanalyticssite.Setup,
		pagesdomain.Setup,
		pagesproject.Setup,
		argosmartrouting.Setup,
		argotieredcaching.Setup,
		cloudconnectorrules.Setup,
		custompageasset.Setup,
		custompages.Setup,
		googletaggateway.Setup,
		managedtransforms.Setup,
		monetizationrules.Setup,
		nelsetting.Setup,
		observatoryscheduledtest.Setup,
		origincloudregion.Setup,
		pagerule.Setup,
		precursor.Setup,
		regionalhostname.Setup,
		regionaltieredcache.Setup,
		spectrumapplication.Setup,
		tieredcache.Setup,
		urlnormalizationsettings.Setup,
		web3hostname.Setup,
		zonecachereserve.Setup,
		zonecachevariants.Setup,
		zonesetting.Setup,
		zonetracing.Setup,
		zonetracingrules.Setup,
		providerconfig.Setup,
		accessrule.Setup,
		aisecurity.Setup,
		aisecuritycustomtopics.Setup,
		botmanagement.Setup,
		contentscanning.Setup,
		contentscanningexpression.Setup,
		fieldextractor.Setup,
		filter.Setup,
		firewallrule.Setup,
		leakedcredentialcheck.Setup,
		leakedcredentialcheckrule.Setup,
		pageshieldpolicy.Setup,
		ratelimit.Setup,
		rulelist.Setup,
		rulelistitem.Setup,
		ruleset.Setup,
		turnstilewidget.Setup,
		zonelockdown.Setup,
		d1database.Setup,
		hyperdriveconfig.Setup,
		pipeline.Setup,
		pipelinesink.Setup,
		pipelinestream.Setup,
		queue.Setup,
		queueconsumer.Setup,
		r2bucket.Setup,
		r2bucketcors.Setup,
		r2bucketeventnotification.Setup,
		r2bucketlifecycle.Setup,
		r2bucketlock.Setup,
		r2bucketsippy.Setup,
		r2customdomain.Setup,
		r2datacatalog.Setup,
		r2manageddomain.Setup,
		authenticatedoriginpulls.Setup,
		authenticatedoriginpullscertificate.Setup,
		authenticatedoriginpullshostnamecertificate.Setup,
		authenticatedoriginpullssettings.Setup,
		certificateauthoritieshostnameassociations.Setup,
		certificatepack.Setup,
		clientcertificate.Setup,
		ctalerting.Setup,
		customcsr.Setup,
		customhostname.Setup,
		customhostnamefallbackorigin.Setup,
		customorigintruststore.Setup,
		customssl.Setup,
		hostnametlssetting.Setup,
		keylesscertificate.Setup,
		mtlscertificate.Setup,
		origincacertificate.Setup,
		origintlscompliancemodes.Setup,
		totaltls.Setup,
		universalsslsetting.Setup,
		zoneautoorigintlskex.Setup,
		healthcheck.Setup,
		loadbalancer.Setup,
		loadbalancermonitor.Setup,
		loadbalancermonitorgroup.Setup,
		loadbalancerpool.Setup,
		waitingroom.Setup,
		waitingroomevent.Setup,
		waitingroomrules.Setup,
		waitingroomsettings.Setup,
		zerotrustconnectivitysettings.Setup,
		zerotrustnetworkhostnameroute.Setup,
		zerotrusttunnelcloudflared.Setup,
		zerotrusttunnelcloudflaredconfig.Setup,
		zerotrusttunnelcloudflaredroute.Setup,
		zerotrusttunnelcloudflaredvirtualnetwork.Setup,
		zerotrusttunnelwarpconnector.Setup,
		zerotrusttunnelwarpconnectorconfig.Setup,
		flagshipapp.Setup,
		flagshipflag.Setup,
		secretsstore.Setup,
		secretsstoresecret.Setup,
		snippet.Setup,
		snippetrules.Setup,
		snippets.Setup,
		worker.Setup,
		workerscrontrigger.Setup,
		workerscustomdomain.Setup,
		workersdeployment.Setup,
		workersforplatformsdispatchnamespace.Setup,
		workerskv.Setup,
		workerskvnamespace.Setup,
		workersroute.Setup,
		workersscript.Setup,
		workersscriptsubdomain.Setup,
		workerversion.Setup,
		workflow.Setup,
		zerotrustorganization.Setup,
		zerotrustorganizationtrustsettings.Setup,
		zone.Setup,
		zonesubscription.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		zerotrustaccessaicontrolsmcpportal.SetupGated,
		zerotrustaccessaicontrolsmcpserver.SetupGated,
		zerotrustaccessapplication.SetupGated,
		zerotrustaccesscustompage.SetupGated,
		zerotrustaccessgroup.SetupGated,
		zerotrustaccessidentityprovider.SetupGated,
		zerotrustaccessinfrastructuretarget.SetupGated,
		zerotrustaccesskeyconfiguration.SetupGated,
		zerotrustaccessmtlscertificate.SetupGated,
		zerotrustaccessmtlshostnamesettings.SetupGated,
		zerotrustaccesspolicy.SetupGated,
		zerotrustaccessservicetoken.SetupGated,
		zerotrustaccessshortlivedcertificate.SetupGated,
		zerotrustaccesstag.SetupGated,
		apishield.SetupGated,
		apishielddiscoveryoperation.SetupGated,
		apishieldoperation.SetupGated,
		apishieldoperationschemavalidationsettings.SetupGated,
		apishieldschema.SetupGated,
		apishieldschemavalidationsettings.SetupGated,
		schemavalidationoperationsettings.SetupGated,
		schemavalidationschemas.SetupGated,
		schemavalidationsettings.SetupGated,
		tokenvalidationconfig.SetupGated,
		tokenvalidationrules.SetupGated,
		zerotrustcasbfindingtype.SetupGated,
		zerotrustcasbintegration.SetupGated,
		zerotrustcasbpolicy.SetupGated,
		zerotrustcasbwebhook.SetupGated,
		zerotrustcwsbasicauthcredential.SetupGated,
		zerotrustcwsbasicauthsecret.SetupGated,
		zerotrustcwsdeployment.SetupGated,
		zerotrustcwsdomainacl.SetupGated,
		zerotrustcwspolicy.SetupGated,
		zerotrustcwspolicyset.SetupGated,
		zerotrustcwsregometadata.SetupGated,
		zerotrustcwsregomodule.SetupGated,
		zerotrustcwstenantstructure.SetupGated,
		zerotrustcwstenantstructurenode.SetupGated,
		zerotrustcwsworkload.SetupGated,
		zerotrustdevicecustomprofile.SetupGated,
		zerotrustdevicecustomprofilelocaldomainfallback.SetupGated,
		zerotrustdevicedefaultprofile.SetupGated,
		zerotrustdevicedefaultprofilecertificates.SetupGated,
		zerotrustdevicedefaultprofilelocaldomainfallback.SetupGated,
		zerotrustdevicedeploymentgroups.SetupGated,
		zerotrustdeviceipprofile.SetupGated,
		zerotrustdevicemanagednetworks.SetupGated,
		zerotrustdevicepostureintegration.SetupGated,
		zerotrustdeviceposturerule.SetupGated,
		zerotrustdevicesettings.SetupGated,
		zerotrustdevicesubnet.SetupGated,
		zerotrustdexrule.SetupGated,
		zerotrustdextest.SetupGated,
		zerotrustdlpcustomentry.SetupGated,
		zerotrustdlpcustomprofile.SetupGated,
		zerotrustdlpdataclass.SetupGated,
		zerotrustdlpdataset.SetupGated,
		zerotrustdlpdatatag.SetupGated,
		zerotrustdlpdatatagcategory.SetupGated,
		zerotrustdlpentry.SetupGated,
		zerotrustdlpintegrationentry.SetupGated,
		zerotrustdlppredefinedentry.SetupGated,
		zerotrustdlppredefinedprofile.SetupGated,
		zerotrustdlpproximityvalidator.SetupGated,
		zerotrustdlpsensitivitygroup.SetupGated,
		zerotrustdlpsensitivitylevel.SetupGated,
		zerotrustdlpsensitivitylevelorder.SetupGated,
		zerotrustdlpsettings.SetupGated,
		dnsfirewall.SetupGated,
		dnsrecord.SetupGated,
		dnszonetransfersacl.SetupGated,
		dnszonetransfersincoming.SetupGated,
		dnszonetransfersoutgoing.SetupGated,
		dnszonetransferspeer.SetupGated,
		dnszonetransferstsig.SetupGated,
		zonednssec.SetupGated,
		zonednssettings.SetupGated,
		zonehold.SetupGated,
		emailroutingaddress.SetupGated,
		emailroutingcatchall.SetupGated,
		emailroutingdns.SetupGated,
		emailroutingrule.SetupGated,
		emailroutingsettings.SetupGated,
		emailsecurityallowpolicy.SetupGated,
		emailsecurityblocksender.SetupGated,
		emailsecuritydomain.SetupGated,
		emailsecurityimpersonationregistry.SetupGated,
		emailsecuritytrusteddomains.SetupGated,
		emailsendingsubdomain.SetupGated,
		zerotrustdnslocation.SetupGated,
		zerotrustgatewaycertificate.SetupGated,
		zerotrustgatewaylogging.SetupGated,
		zerotrustgatewaypacfile.SetupGated,
		zerotrustgatewaypolicy.SetupGated,
		zerotrustgatewayproxyendpoint.SetupGated,
		zerotrustgatewaysettings.SetupGated,
		zerotrustlist.SetupGated,
		zerotrustresourcelibraryapplication.SetupGated,
		zerotrustriskbehavior.SetupGated,
		zerotrustriskscoringintegration.SetupGated,
		account.SetupGated,
		accountdnssettings.SetupGated,
		accountdnssettingsinternalview.SetupGated,
		accountmember.SetupGated,
		accountsubscription.SetupGated,
		accounttoken.SetupGated,
		apitoken.SetupGated,
		oauthclient.SetupGated,
		organization.SetupGated,
		organizationprofile.SetupGated,
		share.SetupGated,
		sharerecipient.SetupGated,
		shareresource.SetupGated,
		ssoconnector.SetupGated,
		user.SetupGated,
		useragentblockingrule.SetupGated,
		usergroup.SetupGated,
		usergroupmembers.SetupGated,
		cloudforceonerequest.SetupGated,
		cloudforceonerequestasset.SetupGated,
		cloudforceonerequestmessage.SetupGated,
		cloudforceonerequestpriority.SetupGated,
		vulnerabilityscannercredential.SetupGated,
		vulnerabilityscannercredentialset.SetupGated,
		vulnerabilityscannertargetenvironment.SetupGated,
		aigateway.SetupGated,
		aigatewaydynamicrouting.SetupGated,
		aisearchinstance.SetupGated,
		aisearchnamespace.SetupGated,
		aisearchtoken.SetupGated,
		callssfuapp.SetupGated,
		callsturnapp.SetupGated,
		image.SetupGated,
		imagevariant.SetupGated,
		moqrelay.SetupGated,
		stream.SetupGated,
		streamaudiotrack.SetupGated,
		streamcaptionlanguage.SetupGated,
		streamdownload.SetupGated,
		streamkey.SetupGated,
		streamliveinput.SetupGated,
		streamwatermark.SetupGated,
		streamwebhook.SetupGated,
		addressmap.SetupGated,
		byoipprefix.SetupGated,
		connectivitydirectoryservice.SetupGated,
		dlsprefixbinding.SetupGated,
		magicnetworkmonitoringconfiguration.SetupGated,
		magicnetworkmonitoringrule.SetupGated,
		magictransitcf1site.SetupGated,
		magictransitconnector.SetupGated,
		magictransitsite.SetupGated,
		magictransitsiteacl.SetupGated,
		magictransitsitelan.SetupGated,
		magictransitsitewan.SetupGated,
		magicwanbgpfilterprofile.SetupGated,
		magicwangretunnel.SetupGated,
		magicwanipsectunnel.SetupGated,
		magicwanstaticroute.SetupGated,
		logexplorerdataset.SetupGated,
		logpullretention.SetupGated,
		logpushjob.SetupGated,
		logpushownershipchallenge.SetupGated,
		notificationpolicy.SetupGated,
		notificationpolicywebhooks.SetupGated,
		webanalyticsrule.SetupGated,
		webanalyticssite.SetupGated,
		pagesdomain.SetupGated,
		pagesproject.SetupGated,
		argosmartrouting.SetupGated,
		argotieredcaching.SetupGated,
		cloudconnectorrules.SetupGated,
		custompageasset.SetupGated,
		custompages.SetupGated,
		googletaggateway.SetupGated,
		managedtransforms.SetupGated,
		monetizationrules.SetupGated,
		nelsetting.SetupGated,
		observatoryscheduledtest.SetupGated,
		origincloudregion.SetupGated,
		pagerule.SetupGated,
		precursor.SetupGated,
		regionalhostname.SetupGated,
		regionaltieredcache.SetupGated,
		spectrumapplication.SetupGated,
		tieredcache.SetupGated,
		urlnormalizationsettings.SetupGated,
		web3hostname.SetupGated,
		zonecachereserve.SetupGated,
		zonecachevariants.SetupGated,
		zonesetting.SetupGated,
		zonetracing.SetupGated,
		zonetracingrules.SetupGated,
		providerconfig.SetupGated,
		accessrule.SetupGated,
		aisecurity.SetupGated,
		aisecuritycustomtopics.SetupGated,
		botmanagement.SetupGated,
		contentscanning.SetupGated,
		contentscanningexpression.SetupGated,
		fieldextractor.SetupGated,
		filter.SetupGated,
		firewallrule.SetupGated,
		leakedcredentialcheck.SetupGated,
		leakedcredentialcheckrule.SetupGated,
		pageshieldpolicy.SetupGated,
		ratelimit.SetupGated,
		rulelist.SetupGated,
		rulelistitem.SetupGated,
		ruleset.SetupGated,
		turnstilewidget.SetupGated,
		zonelockdown.SetupGated,
		d1database.SetupGated,
		hyperdriveconfig.SetupGated,
		pipeline.SetupGated,
		pipelinesink.SetupGated,
		pipelinestream.SetupGated,
		queue.SetupGated,
		queueconsumer.SetupGated,
		r2bucket.SetupGated,
		r2bucketcors.SetupGated,
		r2bucketeventnotification.SetupGated,
		r2bucketlifecycle.SetupGated,
		r2bucketlock.SetupGated,
		r2bucketsippy.SetupGated,
		r2customdomain.SetupGated,
		r2datacatalog.SetupGated,
		r2manageddomain.SetupGated,
		authenticatedoriginpulls.SetupGated,
		authenticatedoriginpullscertificate.SetupGated,
		authenticatedoriginpullshostnamecertificate.SetupGated,
		authenticatedoriginpullssettings.SetupGated,
		certificateauthoritieshostnameassociations.SetupGated,
		certificatepack.SetupGated,
		clientcertificate.SetupGated,
		ctalerting.SetupGated,
		customcsr.SetupGated,
		customhostname.SetupGated,
		customhostnamefallbackorigin.SetupGated,
		customorigintruststore.SetupGated,
		customssl.SetupGated,
		hostnametlssetting.SetupGated,
		keylesscertificate.SetupGated,
		mtlscertificate.SetupGated,
		origincacertificate.SetupGated,
		origintlscompliancemodes.SetupGated,
		totaltls.SetupGated,
		universalsslsetting.SetupGated,
		zoneautoorigintlskex.SetupGated,
		healthcheck.SetupGated,
		loadbalancer.SetupGated,
		loadbalancermonitor.SetupGated,
		loadbalancermonitorgroup.SetupGated,
		loadbalancerpool.SetupGated,
		waitingroom.SetupGated,
		waitingroomevent.SetupGated,
		waitingroomrules.SetupGated,
		waitingroomsettings.SetupGated,
		zerotrustconnectivitysettings.SetupGated,
		zerotrustnetworkhostnameroute.SetupGated,
		zerotrusttunnelcloudflared.SetupGated,
		zerotrusttunnelcloudflaredconfig.SetupGated,
		zerotrusttunnelcloudflaredroute.SetupGated,
		zerotrusttunnelcloudflaredvirtualnetwork.SetupGated,
		zerotrusttunnelwarpconnector.SetupGated,
		zerotrusttunnelwarpconnectorconfig.SetupGated,
		flagshipapp.SetupGated,
		flagshipflag.SetupGated,
		secretsstore.SetupGated,
		secretsstoresecret.SetupGated,
		snippet.SetupGated,
		snippetrules.SetupGated,
		snippets.SetupGated,
		worker.SetupGated,
		workerscrontrigger.SetupGated,
		workerscustomdomain.SetupGated,
		workersdeployment.SetupGated,
		workersforplatformsdispatchnamespace.SetupGated,
		workerskv.SetupGated,
		workerskvnamespace.SetupGated,
		workersroute.SetupGated,
		workersscript.SetupGated,
		workersscriptsubdomain.SetupGated,
		workerversion.SetupGated,
		workflow.SetupGated,
		zerotrustorganization.SetupGated,
		zerotrustorganizationtrustsettings.SetupGated,
		zone.SetupGated,
		zonesubscription.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		zerotrustaccessaicontrolsmcpportal.SetupWebhookWithManager,
		zerotrustaccessaicontrolsmcpserver.SetupWebhookWithManager,
		zerotrustaccessapplication.SetupWebhookWithManager,
		zerotrustaccesscustompage.SetupWebhookWithManager,
		zerotrustaccessgroup.SetupWebhookWithManager,
		zerotrustaccessidentityprovider.SetupWebhookWithManager,
		zerotrustaccessinfrastructuretarget.SetupWebhookWithManager,
		zerotrustaccesskeyconfiguration.SetupWebhookWithManager,
		zerotrustaccessmtlscertificate.SetupWebhookWithManager,
		zerotrustaccessmtlshostnamesettings.SetupWebhookWithManager,
		zerotrustaccesspolicy.SetupWebhookWithManager,
		zerotrustaccessservicetoken.SetupWebhookWithManager,
		zerotrustaccessshortlivedcertificate.SetupWebhookWithManager,
		zerotrustaccesstag.SetupWebhookWithManager,
		apishield.SetupWebhookWithManager,
		apishielddiscoveryoperation.SetupWebhookWithManager,
		apishieldoperation.SetupWebhookWithManager,
		apishieldoperationschemavalidationsettings.SetupWebhookWithManager,
		apishieldschema.SetupWebhookWithManager,
		apishieldschemavalidationsettings.SetupWebhookWithManager,
		schemavalidationoperationsettings.SetupWebhookWithManager,
		schemavalidationschemas.SetupWebhookWithManager,
		schemavalidationsettings.SetupWebhookWithManager,
		tokenvalidationconfig.SetupWebhookWithManager,
		tokenvalidationrules.SetupWebhookWithManager,
		zerotrustcasbfindingtype.SetupWebhookWithManager,
		zerotrustcasbintegration.SetupWebhookWithManager,
		zerotrustcasbpolicy.SetupWebhookWithManager,
		zerotrustcasbwebhook.SetupWebhookWithManager,
		zerotrustcwsbasicauthcredential.SetupWebhookWithManager,
		zerotrustcwsbasicauthsecret.SetupWebhookWithManager,
		zerotrustcwsdeployment.SetupWebhookWithManager,
		zerotrustcwsdomainacl.SetupWebhookWithManager,
		zerotrustcwspolicy.SetupWebhookWithManager,
		zerotrustcwspolicyset.SetupWebhookWithManager,
		zerotrustcwsregometadata.SetupWebhookWithManager,
		zerotrustcwsregomodule.SetupWebhookWithManager,
		zerotrustcwstenantstructure.SetupWebhookWithManager,
		zerotrustcwstenantstructurenode.SetupWebhookWithManager,
		zerotrustcwsworkload.SetupWebhookWithManager,
		zerotrustdevicecustomprofile.SetupWebhookWithManager,
		zerotrustdevicecustomprofilelocaldomainfallback.SetupWebhookWithManager,
		zerotrustdevicedefaultprofile.SetupWebhookWithManager,
		zerotrustdevicedefaultprofilecertificates.SetupWebhookWithManager,
		zerotrustdevicedefaultprofilelocaldomainfallback.SetupWebhookWithManager,
		zerotrustdevicedeploymentgroups.SetupWebhookWithManager,
		zerotrustdeviceipprofile.SetupWebhookWithManager,
		zerotrustdevicemanagednetworks.SetupWebhookWithManager,
		zerotrustdevicepostureintegration.SetupWebhookWithManager,
		zerotrustdeviceposturerule.SetupWebhookWithManager,
		zerotrustdevicesettings.SetupWebhookWithManager,
		zerotrustdevicesubnet.SetupWebhookWithManager,
		zerotrustdexrule.SetupWebhookWithManager,
		zerotrustdextest.SetupWebhookWithManager,
		zerotrustdlpcustomentry.SetupWebhookWithManager,
		zerotrustdlpcustomprofile.SetupWebhookWithManager,
		zerotrustdlpdataclass.SetupWebhookWithManager,
		zerotrustdlpdataset.SetupWebhookWithManager,
		zerotrustdlpdatatag.SetupWebhookWithManager,
		zerotrustdlpdatatagcategory.SetupWebhookWithManager,
		zerotrustdlpentry.SetupWebhookWithManager,
		zerotrustdlpintegrationentry.SetupWebhookWithManager,
		zerotrustdlppredefinedentry.SetupWebhookWithManager,
		zerotrustdlppredefinedprofile.SetupWebhookWithManager,
		zerotrustdlpproximityvalidator.SetupWebhookWithManager,
		zerotrustdlpsensitivitygroup.SetupWebhookWithManager,
		zerotrustdlpsensitivitylevel.SetupWebhookWithManager,
		zerotrustdlpsensitivitylevelorder.SetupWebhookWithManager,
		zerotrustdlpsettings.SetupWebhookWithManager,
		dnsfirewall.SetupWebhookWithManager,
		dnsrecord.SetupWebhookWithManager,
		dnszonetransfersacl.SetupWebhookWithManager,
		dnszonetransfersincoming.SetupWebhookWithManager,
		dnszonetransfersoutgoing.SetupWebhookWithManager,
		dnszonetransferspeer.SetupWebhookWithManager,
		dnszonetransferstsig.SetupWebhookWithManager,
		zonednssec.SetupWebhookWithManager,
		zonednssettings.SetupWebhookWithManager,
		zonehold.SetupWebhookWithManager,
		emailroutingaddress.SetupWebhookWithManager,
		emailroutingcatchall.SetupWebhookWithManager,
		emailroutingdns.SetupWebhookWithManager,
		emailroutingrule.SetupWebhookWithManager,
		emailroutingsettings.SetupWebhookWithManager,
		emailsecurityallowpolicy.SetupWebhookWithManager,
		emailsecurityblocksender.SetupWebhookWithManager,
		emailsecuritydomain.SetupWebhookWithManager,
		emailsecurityimpersonationregistry.SetupWebhookWithManager,
		emailsecuritytrusteddomains.SetupWebhookWithManager,
		emailsendingsubdomain.SetupWebhookWithManager,
		zerotrustdnslocation.SetupWebhookWithManager,
		zerotrustgatewaycertificate.SetupWebhookWithManager,
		zerotrustgatewaylogging.SetupWebhookWithManager,
		zerotrustgatewaypacfile.SetupWebhookWithManager,
		zerotrustgatewaypolicy.SetupWebhookWithManager,
		zerotrustgatewayproxyendpoint.SetupWebhookWithManager,
		zerotrustgatewaysettings.SetupWebhookWithManager,
		zerotrustlist.SetupWebhookWithManager,
		zerotrustresourcelibraryapplication.SetupWebhookWithManager,
		zerotrustriskbehavior.SetupWebhookWithManager,
		zerotrustriskscoringintegration.SetupWebhookWithManager,
		account.SetupWebhookWithManager,
		accountdnssettings.SetupWebhookWithManager,
		accountdnssettingsinternalview.SetupWebhookWithManager,
		accountmember.SetupWebhookWithManager,
		accountsubscription.SetupWebhookWithManager,
		accounttoken.SetupWebhookWithManager,
		apitoken.SetupWebhookWithManager,
		oauthclient.SetupWebhookWithManager,
		organization.SetupWebhookWithManager,
		organizationprofile.SetupWebhookWithManager,
		share.SetupWebhookWithManager,
		sharerecipient.SetupWebhookWithManager,
		shareresource.SetupWebhookWithManager,
		ssoconnector.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		useragentblockingrule.SetupWebhookWithManager,
		usergroup.SetupWebhookWithManager,
		usergroupmembers.SetupWebhookWithManager,
		cloudforceonerequest.SetupWebhookWithManager,
		cloudforceonerequestasset.SetupWebhookWithManager,
		cloudforceonerequestmessage.SetupWebhookWithManager,
		cloudforceonerequestpriority.SetupWebhookWithManager,
		vulnerabilityscannercredential.SetupWebhookWithManager,
		vulnerabilityscannercredentialset.SetupWebhookWithManager,
		vulnerabilityscannertargetenvironment.SetupWebhookWithManager,
		aigateway.SetupWebhookWithManager,
		aigatewaydynamicrouting.SetupWebhookWithManager,
		aisearchinstance.SetupWebhookWithManager,
		aisearchnamespace.SetupWebhookWithManager,
		aisearchtoken.SetupWebhookWithManager,
		callssfuapp.SetupWebhookWithManager,
		callsturnapp.SetupWebhookWithManager,
		image.SetupWebhookWithManager,
		imagevariant.SetupWebhookWithManager,
		moqrelay.SetupWebhookWithManager,
		stream.SetupWebhookWithManager,
		streamaudiotrack.SetupWebhookWithManager,
		streamcaptionlanguage.SetupWebhookWithManager,
		streamdownload.SetupWebhookWithManager,
		streamkey.SetupWebhookWithManager,
		streamliveinput.SetupWebhookWithManager,
		streamwatermark.SetupWebhookWithManager,
		streamwebhook.SetupWebhookWithManager,
		addressmap.SetupWebhookWithManager,
		byoipprefix.SetupWebhookWithManager,
		connectivitydirectoryservice.SetupWebhookWithManager,
		dlsprefixbinding.SetupWebhookWithManager,
		magicnetworkmonitoringconfiguration.SetupWebhookWithManager,
		magicnetworkmonitoringrule.SetupWebhookWithManager,
		magictransitcf1site.SetupWebhookWithManager,
		magictransitconnector.SetupWebhookWithManager,
		magictransitsite.SetupWebhookWithManager,
		magictransitsiteacl.SetupWebhookWithManager,
		magictransitsitelan.SetupWebhookWithManager,
		magictransitsitewan.SetupWebhookWithManager,
		magicwanbgpfilterprofile.SetupWebhookWithManager,
		magicwangretunnel.SetupWebhookWithManager,
		magicwanipsectunnel.SetupWebhookWithManager,
		magicwanstaticroute.SetupWebhookWithManager,
		logexplorerdataset.SetupWebhookWithManager,
		logpullretention.SetupWebhookWithManager,
		logpushjob.SetupWebhookWithManager,
		logpushownershipchallenge.SetupWebhookWithManager,
		notificationpolicy.SetupWebhookWithManager,
		notificationpolicywebhooks.SetupWebhookWithManager,
		webanalyticsrule.SetupWebhookWithManager,
		webanalyticssite.SetupWebhookWithManager,
		pagesdomain.SetupWebhookWithManager,
		pagesproject.SetupWebhookWithManager,
		argosmartrouting.SetupWebhookWithManager,
		argotieredcaching.SetupWebhookWithManager,
		cloudconnectorrules.SetupWebhookWithManager,
		custompageasset.SetupWebhookWithManager,
		custompages.SetupWebhookWithManager,
		googletaggateway.SetupWebhookWithManager,
		managedtransforms.SetupWebhookWithManager,
		monetizationrules.SetupWebhookWithManager,
		nelsetting.SetupWebhookWithManager,
		observatoryscheduledtest.SetupWebhookWithManager,
		origincloudregion.SetupWebhookWithManager,
		pagerule.SetupWebhookWithManager,
		precursor.SetupWebhookWithManager,
		regionalhostname.SetupWebhookWithManager,
		regionaltieredcache.SetupWebhookWithManager,
		spectrumapplication.SetupWebhookWithManager,
		tieredcache.SetupWebhookWithManager,
		urlnormalizationsettings.SetupWebhookWithManager,
		web3hostname.SetupWebhookWithManager,
		zonecachereserve.SetupWebhookWithManager,
		zonecachevariants.SetupWebhookWithManager,
		zonesetting.SetupWebhookWithManager,
		zonetracing.SetupWebhookWithManager,
		zonetracingrules.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		accessrule.SetupWebhookWithManager,
		aisecurity.SetupWebhookWithManager,
		aisecuritycustomtopics.SetupWebhookWithManager,
		botmanagement.SetupWebhookWithManager,
		contentscanning.SetupWebhookWithManager,
		contentscanningexpression.SetupWebhookWithManager,
		fieldextractor.SetupWebhookWithManager,
		filter.SetupWebhookWithManager,
		firewallrule.SetupWebhookWithManager,
		leakedcredentialcheck.SetupWebhookWithManager,
		leakedcredentialcheckrule.SetupWebhookWithManager,
		pageshieldpolicy.SetupWebhookWithManager,
		ratelimit.SetupWebhookWithManager,
		rulelist.SetupWebhookWithManager,
		rulelistitem.SetupWebhookWithManager,
		ruleset.SetupWebhookWithManager,
		turnstilewidget.SetupWebhookWithManager,
		zonelockdown.SetupWebhookWithManager,
		d1database.SetupWebhookWithManager,
		hyperdriveconfig.SetupWebhookWithManager,
		pipeline.SetupWebhookWithManager,
		pipelinesink.SetupWebhookWithManager,
		pipelinestream.SetupWebhookWithManager,
		queue.SetupWebhookWithManager,
		queueconsumer.SetupWebhookWithManager,
		r2bucket.SetupWebhookWithManager,
		r2bucketcors.SetupWebhookWithManager,
		r2bucketeventnotification.SetupWebhookWithManager,
		r2bucketlifecycle.SetupWebhookWithManager,
		r2bucketlock.SetupWebhookWithManager,
		r2bucketsippy.SetupWebhookWithManager,
		r2customdomain.SetupWebhookWithManager,
		r2datacatalog.SetupWebhookWithManager,
		r2manageddomain.SetupWebhookWithManager,
		authenticatedoriginpulls.SetupWebhookWithManager,
		authenticatedoriginpullscertificate.SetupWebhookWithManager,
		authenticatedoriginpullshostnamecertificate.SetupWebhookWithManager,
		authenticatedoriginpullssettings.SetupWebhookWithManager,
		certificateauthoritieshostnameassociations.SetupWebhookWithManager,
		certificatepack.SetupWebhookWithManager,
		clientcertificate.SetupWebhookWithManager,
		ctalerting.SetupWebhookWithManager,
		customcsr.SetupWebhookWithManager,
		customhostname.SetupWebhookWithManager,
		customhostnamefallbackorigin.SetupWebhookWithManager,
		customorigintruststore.SetupWebhookWithManager,
		customssl.SetupWebhookWithManager,
		hostnametlssetting.SetupWebhookWithManager,
		keylesscertificate.SetupWebhookWithManager,
		mtlscertificate.SetupWebhookWithManager,
		origincacertificate.SetupWebhookWithManager,
		origintlscompliancemodes.SetupWebhookWithManager,
		totaltls.SetupWebhookWithManager,
		universalsslsetting.SetupWebhookWithManager,
		zoneautoorigintlskex.SetupWebhookWithManager,
		healthcheck.SetupWebhookWithManager,
		loadbalancer.SetupWebhookWithManager,
		loadbalancermonitor.SetupWebhookWithManager,
		loadbalancermonitorgroup.SetupWebhookWithManager,
		loadbalancerpool.SetupWebhookWithManager,
		waitingroom.SetupWebhookWithManager,
		waitingroomevent.SetupWebhookWithManager,
		waitingroomrules.SetupWebhookWithManager,
		waitingroomsettings.SetupWebhookWithManager,
		zerotrustconnectivitysettings.SetupWebhookWithManager,
		zerotrustnetworkhostnameroute.SetupWebhookWithManager,
		zerotrusttunnelcloudflared.SetupWebhookWithManager,
		zerotrusttunnelcloudflaredconfig.SetupWebhookWithManager,
		zerotrusttunnelcloudflaredroute.SetupWebhookWithManager,
		zerotrusttunnelcloudflaredvirtualnetwork.SetupWebhookWithManager,
		zerotrusttunnelwarpconnector.SetupWebhookWithManager,
		zerotrusttunnelwarpconnectorconfig.SetupWebhookWithManager,
		flagshipapp.SetupWebhookWithManager,
		flagshipflag.SetupWebhookWithManager,
		secretsstore.SetupWebhookWithManager,
		secretsstoresecret.SetupWebhookWithManager,
		snippet.SetupWebhookWithManager,
		snippetrules.SetupWebhookWithManager,
		snippets.SetupWebhookWithManager,
		worker.SetupWebhookWithManager,
		workerscrontrigger.SetupWebhookWithManager,
		workerscustomdomain.SetupWebhookWithManager,
		workersdeployment.SetupWebhookWithManager,
		workersforplatformsdispatchnamespace.SetupWebhookWithManager,
		workerskv.SetupWebhookWithManager,
		workerskvnamespace.SetupWebhookWithManager,
		workersroute.SetupWebhookWithManager,
		workersscript.SetupWebhookWithManager,
		workersscriptsubdomain.SetupWebhookWithManager,
		workerversion.SetupWebhookWithManager,
		workflow.SetupWebhookWithManager,
		zerotrustorganization.SetupWebhookWithManager,
		zerotrustorganizationtrustsettings.SetupWebhookWithManager,
		zone.SetupWebhookWithManager,
		zonesubscription.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
