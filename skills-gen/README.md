# Generate the agent skills index

Reads the skills from the `imports/skills` submodule and writes them to
`static/.well-known/agent-skills`, with `index.json` as described in the
[Agent Skills Discovery RFC](https://github.com/cloudflare/agent-skills-discovery-rfc).

Netlify runs this before Hugo. To run it locally:

    git submodule update --init imports/skills
    make
