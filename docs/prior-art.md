# Prior art

Others found most of what bloodhound does. This page names each paper and project it took an idea from, and what it took.

## How it tells an LLM from a person

- [Ghostbuster](https://arxiv.org/abs/2305.15047): short runs of words, weighed and joined by a linear rule, tell much without a large model. `grams` and `letters` are built that way. Some of its texts are among those bloodhound learned from.

- [NotAI.AI](https://arxiv.org/abs/2603.05617): countable features of style come close to a neural model, and several kinds together do better than one. So the modules are joined by learned weights.

- [Do LLMs write like humans?](https://arxiv.org/abs/2410.16107): models use some word forms, such as those in -ing, far more than people. `rhythm` counts endings.

- [SlopBench](https://arxiv.org/abs/2609.33905) and [prosode-slop](https://github.com/jordan-gibbs/prosode-slop): how evenly long sentences and paragraphs are. `rhythm` measures it.

- [Do LLMs produce texts with "human-like" lexical diversity?](https://arxiv.org/abs/2508.00086): how many different words a text has. It is one of `rhythm`'s values.

- [Interpretable Stylistic Variation](https://arxiv.org/abs/2604.14111): a word that models leave out is a sign too. So each weight can speak for either side.

## How it tells the models apart

- [Excess vocabulary](https://arxiv.org/abs/2406.07016): count which words became too frequent, rather than collect suspicious ones by hand.

- [Slop-lint](https://github.com/eric-sabe/slop-lint): hold one model against the others on the same prompts, so that the topic gives nothing away. Bloodhound's thirteen models wrote on the same 320 topics.

## The methods

These are older than any LLM detector:

- [Tf–idf](https://en.wikipedia.org/wiki/Tf%E2%80%93idf): a word counts more the rarer it is elsewhere.

- [Adaptive restart](https://arxiv.org/abs/1204.3982): the weights of the logistic regression are found by Nesterov's method, which starts its swing again when it leads uphill.

- [Calibration](https://arxiv.org/abs/1706.04599): one number, found on texts nothing else learned from, makes 80% sure mean about 80% right.

- [Feature hashing](https://arxiv.org/abs/0902.2206): a piece of text is looked up by a number made from it, not by its letters. Bloodhound keeps one place for each piece, where the paper lets them share.

## How it is measured

- [RAID](https://arxiv.org/abs/2405.07940): a hit rate only counts beside a fixed share of false alarms.

- [Binoculars](https://arxiv.org/abs/2401.12070): false alarms have to be few, and that is where detectors are held against each other.

- [How Short Is Too Short?](https://arxiv.org/abs/2611.10901): short texts are harder, so each number is also given by length.

- [Stopslop's report](https://github.com/mgiovani/stopslop/blob/main/bench/corpus_report.md): lists of phrases flag many people's texts. It also keeps the ideas that failed, as bloodhound does.

- [GPT detectors are biased against non-native English writers](https://arxiv.org/abs/2304.02819): false alarms hit people who write in a second language hardest. Bloodhound hasn't measured that yet.

## Read, but not used

- [DetectGPT](https://arxiv.org/abs/2301.11305) and [GPT-who](https://arxiv.org/abs/2310.06202) measure how much a text surprises a language model. Bloodhound runs none.

- [ZipPy](https://github.com/thinkst/zippy) compresses a text beside LLM texts, and looks how small it gets. That may become a module.

- [People who frequently use ChatGPT](https://arxiv.org/abs/2501.15654) tell its articles from people's almost without error. So there is something to find.

## Measured beside it

Bloodhound's [comparison](../README.md#compared-with-others) ran each of these on the same texts:

- **Models that learned the difference:** [Desklib](https://huggingface.co/desklib/ai-text-detector-v1.01), [Fakespot](https://huggingface.co/fakespot-ai/roberta-base-ai-text-detection-v1), [OpenAI's detector](https://huggingface.co/openai-community/roberta-base-openai-detector), [Open-Detector](https://github.com/Imalwayshere/Open-Detector), [ReMoDetect](https://huggingface.co/hyunseoki/ReMoDetect-deberta), [SuperAnnotate](https://huggingface.co/SuperAnnotate/ai-detector-low-fpr) and [TMR](https://huggingface.co/Oxidane/tmr-ai-text-detector).
- **How much a text surprises a model:** [Binoculars](https://github.com/ahans30/Binoculars) and [Fast-DetectGPT](https://github.com/baoguangsheng/fast-detect-gpt), as [SlopTotal](https://github.com/pablocaeg/sloptotal) runs them.
- **Counting signs:** [lmscan](https://github.com/stef41/lmscan), the [Lynote analyzer](https://github.com/lynote-ai/ai-text-detector), [proseguard](https://github.com/racetozero/proseguard), [prosode-slop](https://github.com/jordan-gibbs/prosode-slop), [slop-lint](https://github.com/eric-sabe/slop-lint) and [ZipPy](https://github.com/thinkst/zippy).
