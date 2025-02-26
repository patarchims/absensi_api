# API ABENSI SEKOLAH
api yang digunakan untuk server sekolah



#SETUP PADA REDHAT ETERPRISE LINUX
/etc/system/systemd

[Unit]
Description=Web Services
ConditionPathExists=/usr/local/bin/absensi_api
After=network.target

[Service]
Type=simple
User=root
Group=root

WorkingDirectory=/usr/local/bin/absensi_api
ExecStart=/usr/local/bin/absensi_api/webapi
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target


dengan nama file => webapi.service;


