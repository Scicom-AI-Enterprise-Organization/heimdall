I have developed 2 cli tools, called teleport-setup and secret-manager.

Teleport-setup/scicom-helper:
Teleport wrapper
Interactive. Fully interactive. Just run teleport-setup/scicom-helper without extra command, and it will give me all the options.

Secret-manager:
AWS Secret Manager wrapper
Interactive, but require initial command to get into interactive mode. Like ./secret-manager get secrets.
Folder location: /Users/adhasahar/dev/secret-manager

I need your help to combine this into 1 single cli tool, called heimdall. I can be fully interactive, it can be command based. Like heimdall teleport <extra command>or heimdall secret-manager <extra command>.

When I run heimdall command, it will prompt me which set of tools I want to use, which in this case will be, teleport or secret-manager. I will show a menu like
1. Teleport
2. Secret-manager

If I run heimdall --help, it needs to show me what's the available options for that respective command only.
Like heimdall --help
should not be the same as
heimdall teleport --help or heimdall secret-manager --help.

Please help me plan first

# Phase 2 Plan
sealed-secret wrapper

Convert all *.plain.yaml into *.sealed.yaml inside the current directory. Use the public key inside the repo to seal the secret.
Before converting, please show user what *.plain.yaml detected before proceeding
And
For each of the top level command available, can you make sure the cli is exist before?
Teleport -> tsh command needs to be available
Secrets Manager -> aws cli must be available