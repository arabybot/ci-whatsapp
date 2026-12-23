---
name: WhatsApp Notify
description: Tell your team on WhatsApp how a pipeline ended, over the official WhatsApp Business API.
author: ArabyBot
tags: [notifications, chat, whatsapp]
icon: https://arabybot.com/assets/img/play-icon-512.png
containerImage: ghcr.io/arabybot/ci-whatsapp
containerImageUrl: https://github.com/arabybot/ci-whatsapp/pkgs/container/ci-whatsapp
url: https://github.com/arabybot/ci-whatsapp
---

Writes to the people you choose on WhatsApp when a pipeline fails or passes: the repository, the branch, the last change
and a link to the run. Messages go out from your own business number through [ArabyBot](https://arabybot.com), a Meta
Business Partner.

```yaml
steps:
  - name: tell the team
    image: ghcr.io/arabybot/ci-whatsapp:1
    settings:
      key:
        from_secret: arabybot_key
      to: [201001234567, 966501234567]
      template: server_alert
    when:
      - status: failure
```

You need an ArabyBot account with Developer tools and a WhatsApp number connected to it. The send key comes from
**Developer tools** in the dashboard. [The integration's page](https://arabybot.com/integrations/github-actions?lang=en)
walks through it.

## The template

WhatsApp delivers a business message at any hour only when it uses a template that Meta approved. Make one in the
_utility_ category with two variables, for example:

> Server alert: {{1}}
> Details: {{2}}
> Sent by your monitoring system.

The first variable gets `[FAILED] octocat/shop main`, and the second gets the last change, its author and the link.
The same template serves [alerts from Prometheus and Grafana](https://arabybot.com/integrations/prometheus) too.

## Settings

| Settings Name | Default                | Description                                                                                     |
| ------------- | ---------------------- | ----------------------------------------------------------------------------------------------- |
| `key`         | _none_                 | The send key, `abk_…`. Keep it in a secret                                                      |
| `to`          | _none_                 | The phones, with their country codes                                                            |
| `template`    | _none_                 | The approved template's name                                                                    |
| `language`    | `en`                   | The template's language                                                                         |
| `variables`   | `{title}`, `{details}` | The template's variables, in order                                                              |
| `text`        | title and details      | The text when there is no template. WhatsApp delivers it only within 24 hours of the person's last message to your number |
| `from`        | _none_                 | The number to send from, when the key has more than one                                         |
| `status`      | the pipeline's         | Another word for how it ended                                                                   |

`variables` and `text` can hold `{title}`, `{details}`, `{status}`, `{repo}`, `{branch}`, `{commit}`, `{message}`,
`{author}`, `{link}` and `{number}`.

A step that runs twice in the same pipeline does not write twice. The step fails when a phone was not reached; add
`failure: ignore` to keep the pipeline green. The log shows only the ends of each phone number.
