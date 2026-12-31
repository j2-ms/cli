# Ubiquitous Language

Use these terms when designing the [experience](VISION.md), discussing
a change and writing tests. On screen, use the operator’s own words for
the task. Someone can finish setup without knowing what a renderer is.

## People and tasks

| Term | Meaning |
| --- | --- |
| **Operator** | The person using a CLI to get something done. |
| **Command author** | The person building or changing a command in a product. |
| **Application** | The product using these components. It owns the commands, checks, permissions, state and actions. |
| **Task** | What the operator wants to accomplish, such as finishing setup. It may span several commands or visits. |
| **Command** | An invocation the operator can run, such as `stacksmith setup`. A command in help describes an available action. Showing it never runs it. |
| **Target** | The specific host, agent or other resource a task affects. Include enough context to distinguish it from another one. |

## Parts of a conversation

| Term | Meaning |
| --- | --- |
| **Component** | A reusable part of the interaction with a purpose, such as a help section, check result or question. |
| **Renderer** | The code that lays out components for a particular output stream. It accounts for available columns, color and supported symbols. |
| **Transcript** | A sequence of displayed lines and any operator responses. Use fictional examples in reviews and tests. Omit secrets. |
| **Field** | A label and a value, such as `Host: cedar`. |
| **Literal** | Text to copy exactly, such as a command, URL or identifier. The application validates the value and quotes command arguments for the intended shell. The renderer neutralizes terminal control characters and keeps the text on one logical line, even when the terminal wraps it visually. |
| **Cue** | A word, symbol or use of color that helps someone recognize a question, warning or result. The words carry the meaning on their own. |
| **Progress** | The step currently under way. It calls for no answer and promises no outcome. |
| **Check** | A test of a specific condition. **Passed** means evidence supports it. **Failed** means evidence contradicts it. **Unverified** means evidence is missing or inconclusive. |
| **Next step** | A concrete action the operator can take from the last confirmed state. Name where to do it, especially when moving to a browser or another host. |

## Decisions and recovery

| Term | Meaning |
| --- | --- |
| **Review** | The target, proposed action, consequences, what will remain and any recovery limits shown before a decision. |
| **Question** | A request for input. A **default** is the answer selected by pressing Enter. Show it explicitly. A consequential change needs an affirmative choice. |
| **Approval** | An explicit yes to the particular action reviewed. A typo, silence, an interruption or a password never supplies it. The application still checks authority and current conditions. |
| **Deferred** | The operator left a decision for later. Say what was saved and how to return. |
| **Interrupted** | The interaction stopped unexpectedly. Which step had been reached determines what can safely happen next. |
| **Unknown outcome** | An action may have started, but its result is unconfirmed. Check the target and available records before considering another attempt. |
| **Recovery** | Establish what happened, then offer a safe way to continue, repair or stop. |

## Output and input

| Term | Meaning |
| --- | --- |
| **Human output** | Text intended for a person. **Plain output** is human output without terminal styling. A person reading a log still needs the target and the result. |
| **Interactive** | The application can ask a person for input and wait for an answer. A noninteractive invocation asks no questions. Either can produce human output. |
| **Machine output** | A format intended for programs, such as versioned JSON. Keep prompts, color and explanatory prose out of the data stream. |
| **Script contract** | The product’s guarantees about data, standard output, standard error and exit status. It covers incomplete results and failures too. |

Keep product vocabulary with [Stacksmith](https://github.com/j2-ms/stacksmith/blob/main/UBIQUITOUS_LANGUAGE.md)
and [Buzz Server](https://github.com/j2-ms/buzz-server/blob/main/UBIQUITOUS_LANGUAGE.md).
