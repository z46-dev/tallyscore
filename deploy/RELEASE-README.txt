Tallyscore release package
==========================

frontend/build.zip
  Static dashboard files. Extract the archive contents into your web server
  document root (for example, /usr/share/nginx/html or /var/www/html).

frontend/nginx.conf
  Nginx server configuration for port 80, including SPA route fallback.

frontend/apache.conf and frontend/apache.htaccess
  Apache virtual host and SPA route fallback for port 80. Enable mod_rewrite.

frontend/netlify.toml
  Netlify config for deploying this package: Netlify extracts build.zip into
  a site directory, then publishes it with SPA route fallback.

engine/tallyscore-<os>-<arch>[.exe]
  Engine binary for each listed operating system and architecture. Run it with
  the listen subcommand and provide your competition config, for example:
  tallyscore-linux-amd64 listen --config ./config.json

The engine expects its competition config and check scripts to be supplied
separately. The dashboard connects to the engine URL entered on its first page.
