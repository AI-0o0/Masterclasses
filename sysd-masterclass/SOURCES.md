# Sources

This bibliography contains sources that chapters may cite by ID. Use exact titles and publication years. When discussing how a real system or organization works, phrase claims as publicly described in a specific source and cite that source. Do not turn a source's benchmark or implementation detail into a universal guarantee. Expand this file as chapters add claims; do not invent citations.

## Foundational books and papers

- **[S01]** Martin Kleppmann and Chris Riccomini, *Designing Data-Intensive Applications*, 2nd ed., O’Reilly Media, February 2026. ISBN 9781098119058. [Publisher page](https://www.oreilly.com/library/view/designing-data-intensive/9781098119058/). Used for current data-system foundations, storage engines, replication, partitioning and transaction concepts.
- **[S02]** Betsy Beyer, Chris Jones, Christof Leng, David Huska, Jennifer Petoff and Niall Richard Murphy, editors, *Site Reliability Engineering*, 2nd ed., O’Reilly Media, September 2026. ISBN 9798341607675. [Publisher page](https://www.oreilly.com/library/view/site-reliability-engineering/9798341607675/). Used for current SLO, error-budget and operational practice. Examples about Google are framed as publicly described in the book, not as universal templates.
- <a id="s03"></a> **[S03]** Betsy Beyer, Niall Richard Murphy, David K. Rensin, Kent Kawahara and Stephen Thorne, editors, *The Site Reliability Workbook: Practical Ways to Implement SRE*, O’Reilly Media, 2018. [Official online workbook](https://sre.google/workbook/table-of-contents/). Used for applied SLO and error-budget practices.
- **[S04]** Diego Ongaro and John Ousterhout, “In Search of an Understandable Consensus Algorithm,” *2014 USENIX Annual Technical Conference (USENIX ATC 14)*, 2014, pp. 305–319. [USENIX paper page](https://www.usenix.org/conference/atc14/technical-sessions/presentation/ongaro). Used for Raft's replicated-log design and safety reasoning.
- **[S05]** Michael Nygard, “Documenting Architecture Decisions,” Cognitect, November 15, 2011. [Article](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions). Used for lightweight architecture decision records; the course's extended ADR fields are an instructional template, not a verbatim reproduction.
- <a id="s06"></a> **[S06]** Martin Kleppmann, *Designing Data-Intensive Applications: The Big Ideas Behind Reliable, Scalable, and Maintainable Systems*, 1st ed., O’Reilly Media, 2017. ISBN 978-1-491-90306-3. [Publisher page](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/). Retained for edition-specific chapter/page references; prefer S01 for current reading.
- <a id="s07"></a> **[S07]** Betsy Beyer, Chris Jones, Jennifer Petoff and Niall Richard Murphy, editors, *Site Reliability Engineering: How Google Runs Production Systems*, 1st ed., O’Reilly Media, 2016. ISBN 978-1-491-92912-4. [Official online book](https://sre.google/sre-book/table-of-contents/). Retained for edition-specific references; prefer S02 for current reading.
- **[S08]** Eric Rescorla, “The Transport Layer Security (TLS) Protocol Version 1.3,” RFC 9846, IETF, July 2026. [RFC Editor](https://www.rfc-editor.org/info/rfc9846/). This revision obsoletes RFC 8446; use it for the current TLS 1.3 specification.
- <a id="s09"></a> **[S09]** John D. C. Little, “A Proof for the Queuing Formula: L = λW,” *Operations Research* 9(3), 1961, pp. 383–387. DOI 10.1287/opre.9.3.383.
- **[S10]** Gene M. Amdahl, “Validity of the Single Processor Approach to Achieving Large Scale Computing Capabilities,” *AFIPS Conference Proceedings* 30, 1967, pp. 483–485.
- **[S11]** Neil J. Gunther, “A General Theory of Computational Scalability Based on Rational Functions,” arXiv:0808.1431, 2008.
- **[S12]** Leslie Lamport, “Paxos Made Simple,” *ACM SIGACT News* 32(4), 2001.
- **[S13]** Leslie Lamport, “Time, Clocks, and the Ordering of Events in a Distributed System,” *Communications of the ACM* 21(7), 1978, pp. 558–565.
- **[S14]** Colin J. Fidge, “Timestamps in Message-Passing Systems That Preserve the Partial Ordering,” *Australian Computer Science Communications* 10(1), 1988, pp. 56–66.
- **[S15]** Sandeep S. Kulkarni et al., “Logical Physical Clocks and Consistent Snapshots in Globally Distributed Databases,” University at Buffalo Technical Report 2014-04, 2014.
- **[S16]** Diego DeCandia et al., “Dynamo: Amazon’s Highly Available Key-value Store,” *Proceedings of SOSP ’07*, 2007. [Amazon Science paper page](https://www.amazon.science/publications/dynamo-amazons-highly-available-key-value-store). When describing Amazon's design, say “as publicly described in the 2007 paper.”
- **[S17]** Fay Chang et al., “Bigtable: A Distributed Storage System for Structured Data,” *Proceedings of OSDI ’06*, 2006. [Google Research paper page](https://research.google/pubs/bigtable-a-distributed-storage-system-for-structured-data/).
- **[S18]** James C. Corbett et al., “Spanner: Google’s Globally-Distributed Database,” *Proceedings of OSDI ’12*, 2012. [Google Research paper page](https://research.google/pubs/spanner-googles-globally-distributed-database/). Treat implementation statements as descriptions in this paper, not promises about a present-day product.
- **[S19]** Jay Kreps, Neha Narkhede and Jun Rao, “Kafka: A Distributed Messaging System for Log Processing,” *NetDB*, 2011.
- **[S20]** Eric A. Brewer, “CAP Twelve Years Later: How the ‘Rules’ Have Changed,” *Computer* 45(2), 2012.
- **[S21]** Daniel J. Abadi, “Consistency Tradeoffs in Modern Distributed Database System Design: CAP is Only Part of the Story,” *Computer* 45(2), 2012.
- **[S22]** Michael J. Fischer, Nancy A. Lynch and Michael S. Paterson, “Impossibility of Distributed Consensus with One Faulty Process,” *Journal of the ACM* 32(2), 1985, pp. 374–382.
- **[S23]** Hector Garcia-Molina and Kenneth Salem, “Sagas,” *Proceedings of the ACM SIGMOD International Conference on Management of Data*, 1987.
- **[S24]** Hal Berenson et al., “A Critique of ANSI SQL Isolation Levels,” *Proceedings of ACM SIGMOD*, 1995.
- **[S25]** Tyler Akidau et al., “The Dataflow Model: A Practical Approach to Balancing Correctness, Latency, and Cost in Massive-Scale, Unbounded, Out-of-Order Data Processing,” *Proceedings of the VLDB Endowment* 8(12), 2015.
- **[S26]** Mike Burrows, “The Chubby Lock Service for Loosely-Coupled Distributed Systems,” *Proceedings of OSDI ’06*, 2006.
- **[S27]** Patrick Hunt et al., “ZooKeeper: Wait-free Coordination for Internet-scale Systems,” *2010 USENIX Annual Technical Conference*, 2010.
- **[S28]** Abhinandan Das, Indranil Gupta and Ashish Motivala, “SWIM: Scalable Weakly-consistent Infection-style Process Group Membership Protocol,” *Proceedings of the 2002 International Conference on Dependable Systems and Networks (DSN)*, 2002, pp. 303–312. [IEEE Xplore record](https://doi.org/10.1109/DSN.2002.1028914).
- **[S29]** Martin Kleppmann, “How to Do Distributed Locking,” 2016. [Author’s article](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html). Pair with a clearly labeled opposing view before discussing Redlock; this is an engineering argument, not a standards ruling.
- **[S30]** Mockapetris, RFC 1034, “Domain Names—Concepts and Facilities,” IETF, 1987; and RFC 1035, “Domain Names—Implementation and Specification,” IETF, 1987.
- **[S31]** Wesley Eddy, editor, RFC 9293, “Transmission Control Protocol (TCP),” IETF, 2022.
- **[S32]** RFC 9110, “HTTP Semantics,” IETF, 2022; RFC 9113, “HTTP/2,” IETF, 2022; RFC 9114, “HTTP/3,” IETF, 2022.
- **[S33]** Ian Fette and Alexey Melnikov, RFC 6455, “The WebSocket Protocol,” IETF, 2011.
- **[S34]** European Parliament and Council, Regulation (EU) 2016/679 (General Data Protection Regulation), 2016. [EUR-Lex](https://eur-lex.europa.eu/eli/reg/2016/679/oj/eng/). Use as a design constraint reference, not legal advice.
- **[S35]** PCI Security Standards Council, *Payment Card Industry Data Security Standard: Requirements and Testing Procedures*, v4.0.1, June 2024. [Document library](https://www.pcisecuritystandards.org/document_library/?document=pci-dss-v4-0). Recheck current version when the chapter is published.
- <a id="s36"></a> **[S36]** Heather Adkins et al., *Building Secure and Reliable Systems: Best Practices for Designing, Implementing, and Maintaining Systems*, O’Reilly Media, 2020. ISBN 978-1-492-08311-5.

- <a id="s37"></a> **[S37]** Jeff Dean, “Software Engineering Advice from Building Large-Scale Distributed Systems,” Stanford CS295 lecture, April 26, 2007, “Numbers Everyone Should Know” slide. [Stanford lecture PDF](https://web.stanford.edu/class/archive/cs/cs295/cs295.1086/lectures/jd.pdf). Historical values are approximate and hardware-dependent; do not treat them as current service guarantees.
- <a id="s38"></a> **[S38]** Jeffrey Dean and Luiz André Barroso, “The Tail at Scale,” *Communications of the ACM* 56(2), February 2013, pp. 74–80. [Google Research publication page](https://research.google/pubs/the-tail-at-scale/). Used for tail-latency mechanisms such as fan-out effects and hedged requests; reported techniques and examples are context-dependent, not universal latency guarantees.
## Source verification status

On 2026-12-22, publisher and official pages were checked for S01–S05; the primary conference record was checked for S28; the original Stanford lecture PDF was checked for S37; and the Google Research publication page was checked for S38. Other entries are bibliography leads and should be rechecked before a chapter relies on edition-specific or current claims.
