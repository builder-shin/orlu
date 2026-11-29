# Developer Dashboards

This folder contains a modified form of the community performance dashboards published on grafana.com (IDs 2542, 2545 and 2539).

The dashboards are modified from the version available on grafana.com since [Grafana doesn't currently support variables](https://github.com/grafana/grafana/issues/10786) in provisioned dashboards and has no way of binding the datasource with the dashboards at the time of provisioning. Instead of falling back to the REST API to effect these changes, the following in-place changes were made to the exported dashboards:
* Remove the top-level `__inputs` key
* Remove the top-level `__requires` key
* Replace all instances of the datasource input variable with `Prometheus`, matching the name of the provisioned datasource.
* Rename the dashboard titles and tags to orlu.

Upon using the dashboards within Grafana however, it immediately adds various missing fields, presumably due to some internal migration. This results in a spurious prompt to "save" the dashboard. To avoid confusion, these changes were subsequently exported and written back into the provisioned dashboards above.
