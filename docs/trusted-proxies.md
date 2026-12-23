# Trusted proxies

By default, the API uses the IP address of the direct connection and ignores
forwarding headers.

If Nginx receives client traffic directly, configure it to overwrite
`X-Real-IP` on every request.

```nginx
location / {
    proxy_pass http://127.0.0.1:3333;
    proxy_set_header X-Real-IP $remote_addr;
}
```

In `app.json`, trust only the IP addresses or CIDR ranges that the API sees
as its proxy peers. For the loopback connection above, use
`"trusted_proxies": ["127.0.0.1"]`. You can also set `APP_TRUSTED_PROXIES`
to a comma-separated list.

For trusted peers, the API uses only `X-Real-IP`. If it is missing or invalid,
the client IP is left empty. If a load balancer sits in front of Nginx,
configure [Nginx's real IP module](https://nginx.org/en/docs/http/ngx_http_realip_module.html)
to resolve the client address from that trusted upstream.
