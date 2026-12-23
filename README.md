# WhatsApp notifications for CI pipelines

[![Tests](https://github.com/arabybot/ci-whatsapp/actions/workflows/tests.yml/badge.svg)](https://github.com/arabybot/ci-whatsapp/actions/workflows/tests.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Tell your team on WhatsApp when a build or a deploy fails, or when it is done. One small container that works as a **GitHub action**, a **Woodpecker** or **Drone** plugin and a **GitLab CI** job.

> **[FAILED] octocat/shop main**
> Fix the cart (sara) https://ci.example.com/repos/1/pipeline/42

Messages go out from your own business number, over the official WhatsApp Business API, through [ArabyBot](https://arabybot.com). You need an ArabyBot account with Developer tools, a WhatsApp number connected to it, and a send key from the dashboard. The key starts with `abk_`. [The integration's page](https://arabybot.com/integrations/github-actions?lang=en) walks through it, in Arabic, English and French.

## GitHub Actions

```yaml
      - uses: arabybot/ci-whatsapp@v1
        if: failure()
        with:
          key: ${{ secrets.ARABYBOT_KEY }}
          to: 201001234567, 966501234567
          template: server_alert
          status: ${{ job.status }}
```

Put it last in the job. With `if: always()` it tells about every run.

## Woodpecker CI

```yaml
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

Drone takes the same step, with `when: { status: [failure] }`.

## GitLab CI

```yaml
tell the team:
  stage: .post
  image:
    name: ghcr.io/arabybot/ci-whatsapp:1
    entrypoint: ['']
  when: on_failure
  variables:
    ARABYBOT_TO: '201001234567, 966501234567'
    ARABYBOT_TEMPLATE: server_alert
    ARABYBOT_STATUS: failure
  script:
    - ci-whatsapp
```

`ARABYBOT_KEY` is a masked variable of the project.

## The template

WhatsApp delivers a business message at any hour only when it uses a template that Meta approved. Make one in ArabyBot under WhatsApp templates, in the *utility* category, with two variables, for example:

> Server alert: {{1}}
> Details: {{2}}
> Sent by your monitoring system.

The same template serves [alerts from Prometheus and Grafana](https://arabybot.com/integrations/prometheus) and [from Zabbix](https://arabybot.com/integrations/zabbix).

Without a template a plain text goes out. WhatsApp delivers it only within 24 hours of that person's last message to your number, so it fits a test more than a team.

## Settings

| Setting | Default | What it is |
| --- | --- | --- |
| `key` | | The send key, `abk_…` |
| `to` | | The phones, with their country codes |
| `template` | | The approved template's name |
| `language` | `en` | The template's language |
| `variables` | `{title}`, `{details}` | The template's variables, in order |
| `text` | title and details | The text, when there is no template |
| `from` | | The number to send from, when the key has more than one |
| `status` | the pipeline's | How it ended: `success`, `failure`, `cancelled` or a word of your own |

`variables` and `text` can hold these words:

| Word | Example |
| --- | --- |
| `{title}` | `[FAILED] octocat/shop main` |
| `{details}` | `Fix the cart (sara) https://ci.example.com/repos/1/pipeline/42` |
| `{status}` | `PASSED`, `FAILED`, `CANCELLED` or `FINISHED` |
| `{repo}`, `{branch}` | `octocat/shop`, `main` or the tag |
| `{commit}`, `{message}`, `{author}` | `0123abcd`, `Fix the cart`, `sara` |
| `{link}`, `{number}` | the run's page, and its number |

In a container outside these systems, the settings are `ARABYBOT_KEY`, `ARABYBOT_TO` and so on.

## Good to know

- **No message goes out twice.** A step that is repeated in the same run finds its first message and says so. A new run writes again.
- **The step fails when a phone was not reached**, with ArabyBot's reason in the log. Use `continue-on-error: true` or `failure: ignore` if it should not stop anything.
- **Phone numbers are shortened in the log**, so a public pipeline does not show them.
- Long commit messages are cut, and the link stays whole.

## Buildkite, Tekton and Argo

- [whatsapp-notify-buildkite-plugin](https://github.com/arabybot/whatsapp-notify-buildkite-plugin): a line in any Buildkite step.
- [tekton-whatsapp](https://github.com/arabybot/tekton-whatsapp): a Tekton task for the `finally` part of a pipeline.
- [argo-whatsapp](https://github.com/arabybot/argo-whatsapp): an Argo Workflows template for the exit handler.

## From your own code

The clients for [Go](https://github.com/arabybot/arabybot-go), [Node.js](https://www.npmjs.com/package/@arabybot/sdk), [Python](https://pypi.org/project/arabybot/) and [PHP](https://packagist.org/packages/arabybot/arabybot-php) send the same messages. The API is described at [arabybot.com/developers](https://arabybot.com/developers).
