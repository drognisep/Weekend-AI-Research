# IMPORTANT NOTE

It's a weird world we live in where it's worth calling out that this research was performed 100% by a human, not an AI.
It's AI research with all AI output clearly noted, and all analysis was performed by deterministic tools (`go fmt`) and human thought.

# Research results

I did some home labing this weekend and got some interesting results.
I'm not _statistically_ confident in these results, it's enough to convince me that the setup has some potential.

While I find it implausible that this setup could realistically replace all coding tasks, and it's even more dubious that this could actually replace a skilled engineer, that isn't the goal.
The goal is to get a private, secure, working setup that I can use as a daily driver to shortcut tedious/boilerplate coding tasks, allow for more effective rapid prototyping, and to effectively offload code review tasks.

**Work notes:**

- [Day 1](worknotes-20260801-01.md): Initial setup and impressions
- [Day 2](worknotes-20260802-01.md): Initial testing and results

## Day 1

This time was mainly spent on set up and configuration, with notes to capture specific details of interest.

Key takeaways:

- This is a foundation for further experimentation. Since I'm starting from zero, getting to 1 is infinitely better.
- Much of this time was spent on clarifying goals and research tangents on agent harnesses (specifically Pi and OpenCode).
  - Key insight here is that distributed processing is likely a requirement for realistic local model use-cases.
- Set up constraints/priorities are better defined:
  - Model should be usable from Windows _without_ a privileged user account.
  - No cost with existing hardware (other than my power bill) and maximum data privacy.
  - Maximize results/potential with model/hardware fit given what's available to me.

## Day 2

For this specific scenario, Gemma performed much better than Qwen.
See [work notes](worknotes-20260802-01.md) for details.

Key takeaways:

- Gemma was able to complete both tasks in a single session without reset.
  - It seems aware of Go and Python standard library features used without a search call.
  - The code for both outputs appear to be well formed.
  - Used a standard library feature heuristic to accomplish the task.
- Qwen had a much harder time.
  - The first and third attempts did not complete their output.
  - The second attempt yielded a truncated line that did not allow the Go code to be properly parsed.
  - The fourth run yielded plausible Python code, but many versions were present in output. This is cumbersome for both manual prompt and agent framework interpretation.
- The performance difference could be attributable to model selection, since Qwen is a 9b parameter model, while Gemma has 12b.
  - However, these were the best available from Ollama given hardware constraints.
  - See the "Set up constraints" section in the [first day's work notes](worknotes-20260801-01.md).

# Conclusion

Results are not yet conclusive. :)

- There is some bias in selection, and a lot more testing is required to verify results under representative conditions.
- A key limitation seems to be the hardware available to me (16GB VRAM).
- Gemma performed better than Qwen with the specific task given, but these are not confident results.
- Despite hardware limitations, model execution was performant enough for interactive use-cases.

# Next steps

While these results are preliminary and inconclusive, I'd like to invest more time to see what's possible.
I find the approaches of OpenCode and Pi to be interesting, and I'd like to set one/both of those up to see what they can do.
