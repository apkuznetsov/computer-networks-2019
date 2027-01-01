module demowasm

go 1.27

require (
	github.com/apkuznetsov/computer-networks-2019/tftp v0.0.0
	github.com/apkuznetsov/computer-networks-2019/tlv v0.0.0
)

// workspace-local codecs: no fake versions, no network
replace (
	github.com/apkuznetsov/computer-networks-2019/tftp => ../../tftp-client-and-server
	github.com/apkuznetsov/computer-networks-2019/tlv => ../../tlv-client-and-server
)
