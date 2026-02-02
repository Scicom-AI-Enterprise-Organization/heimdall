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

# Phase 3 Plan
AWS CLI wrapper, to turn on or off EC2.
The tool will list out available EC2, and its status, On or Off
Let user to turn on or turn off their ec2

AND

If the haven't configured AWS SSO, help me configure it. 
This should be triggered if people use any top level tool that's a aws cli wrapper
Here's my settings. Just need the start url. Role name should be based on what access they have:
[default]
sso_session = default
sso_account_id = 865626945255
sso_role_name = AdministratorAccess
region = ap-southeast-5
output = json
[sso-session default]
sso_start_url = https://aies.awsapps.com/start
sso_region = ap-southeast-5
sso_registration_scopes = sso:account:access

Personally, I like to use this as my default profile so I don't need to provide --profile whenever I use aws cli. My this tool, please let user choose whether to use this a default profile, or use their own. Suggest a profile named "scicom" if people want to use their own, or input their own profile name.

# Phase 4 Plan
I need you to add more functionality in Sealed secret.
First, you need to create a submenu, called Seal, which is the current functionality of top level Sealed Secret option.
Second,