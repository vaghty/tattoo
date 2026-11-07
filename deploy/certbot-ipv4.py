#!/usr/bin/python3
"""Use IPv4 for ACME API calls on this host's broken IPv6 egress route."""
import socket
import sys
import urllib3.util.connection
from certbot.main import main
urllib3.util.connection.allowed_gai_family = lambda: socket.AF_INET
raise SystemExit(main(sys.argv[1:]))
