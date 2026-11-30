Tallyscore release package
==========================

frontend/
  Ready-to-serve dashboard files, including index.html, assets, and the
  SPA fallback .htaccess. Point your web server document root here or copy
  these files into its document root.

frontend/nginx.conf
  Nginx server configuration for port 80, including SPA route fallback.

frontend/apache.conf
  Apache virtual host for port 80. Enable mod_rewrite for the included .htaccess.

frontend/netlify.toml
  Netlify config for publishing the included static site with SPA route fallback.

engine/tallyscore-<os>-<arch>[.exe]
  Engine binary for each listed operating system and architecture. Run it with
  the listen subcommand and provide your competition config, for example:
  tallyscore-linux-amd64 listen --config ./config.json

python/
  Installable Python SDK for authoring check scripts. Install it in the Python
  environment used by the engine with:
    python -m pip install ./python
  Check scripts can then import helpers with:
    from tallyscore import passed, fail, warn, error, timeout

The engine expects its competition config and check scripts to be supplied
separately. The dashboard connects to the engine URL entered on its first page.
