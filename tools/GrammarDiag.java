// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

import org.antlr.v4.runtime.*;
import org.antlr.v4.runtime.atn.*;
import org.antlr.v4.runtime.dfa.DFA;
import org.antlr.v4.runtime.misc.Interval;

import java.lang.reflect.Constructor;
import java.lang.reflect.Method;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;

public class GrammarDiag {
    static class FileStat {
        String path;
        long bytes;
        long lines;
        int tokens;
        double lexMs;
        double parseMs;
        int lexErrors;
        int parseErrors;
    }

    static class AggDecision {
        int decision;
        String ruleName;
        long invocations;
        long timeNs;
        long sllLook;
        long llLook;
        long llFallback;
        long ambiguities;
        long ctxSens;
    }

    static class DiagCollector extends BaseErrorListener {
        int errors = 0;
        final List<String> conflictSamples = new ArrayList<>();
        final Set<String> seenKeys = new HashSet<>();
        final String fileName;
        final String[] ruleNames;
        final CommonTokenStream tokens;

        DiagCollector(String fileName, String[] ruleNames, CommonTokenStream tokens) {
            this.fileName = fileName;
            this.ruleNames = ruleNames;
            this.tokens = tokens;
        }

        @Override
        public void syntaxError(Recognizer<?, ?> recognizer, Object offendingSymbol,
                                int line, int charPositionInLine, String msg, RecognitionException e) {
            errors++;
        }

        @Override
        public void reportAmbiguity(Parser recognizer, DFA dfa, int startIndex, int stopIndex,
                                    boolean exact, BitSet ambigAlts, ATNConfigSet configs) {
            recordSample("AMBIG", dfa, startIndex, stopIndex, ambigAlts);
        }

        private void recordSample(String kind, DFA dfa, int startIndex, int stopIndex, BitSet alts) {
            if (conflictSamples.size() >= 15) return;
            String rule = ruleNames[dfa.atnStartState.ruleIndex];
            String key = kind + ":" + dfa.decision + ":" + alts;
            if (!seenKeys.add(key)) return;

            Token startTok = tokens.get(startIndex);
            String snippet = tokens.getText(Interval.of(startIndex, Math.min(stopIndex, startIndex + 12)));
            snippet = snippet.replace("\r", "").replace("\n", "\\n");
            if (snippet.length() > 50) {
                snippet = snippet.substring(0, 50) + "...";
            }
            conflictSamples.add(String.format("  %-5s d=%-3d %-26s alts=%-8s %s:%d:%d  %s",
                    kind, dfa.decision, rule, alts, fileName,
                    startTok.getLine(), startTok.getCharPositionInLine(), snippet));
        }
    }

    public static void main(String[] args) throws Exception {
        if (args.length < 4) {
            System.err.println("Usage: GrammarDiag <grammarName> <startRule> <topN> <file1> [file2 ...]");
            System.exit(1);
        }

        String grammarName = args[0];
        String startRule = args[1];
        int topN = Integer.parseInt(args[2]);
        String[] files = Arrays.copyOfRange(args, 3, args.length);

        Class<?> lexerClass = Class.forName(grammarName + "Lexer");
        Class<?> parserClass = Class.forName(grammarName + "Parser");
        Constructor<?> lexerCtor = lexerClass.getConstructor(CharStream.class);
        Constructor<?> parserCtor = parserClass.getConstructor(TokenStream.class);
        Method startMethod = parserClass.getMethod(startRule);

        long totalBytes = 0;
        long totalLines = 0;
        long totalTokens = 0;
        long totalDefaultTokens = 0;
        long totalHiddenTokens = 0;
        long totalLexNs = 0;
        long totalParseNs = 0;
        int totalLexErrors = 0;
        int totalParseErrors = 0;

        Map<Integer, Long> tokenTypeCounts = new HashMap<>();
        Vocabulary vocab = null;
        String[] ruleNames = null;
        int lexerDfaStates = 0;
        Map<Integer, AggDecision> aggDecisions = new HashMap<>();
        List<FileStat> fileStats = new ArrayList<>();
        List<String> allConflictSamples = new ArrayList<>();
        Set<String> globalSeenSamples = new HashSet<>();

        // Explicit 1-time cold pass on the first file to measure JVM/JIT warmup
        Path coldPath = Path.of(files[0]);
        long coldT0 = System.nanoTime();
        Lexer coldLexer = (Lexer) lexerCtor.newInstance(CharStreams.fromPath(coldPath));
        coldLexer.removeErrorListeners();
        CommonTokenStream coldTokens = new CommonTokenStream(coldLexer);
        coldTokens.fill();
        long coldT1 = System.nanoTime();
        Parser coldParser = (Parser) parserCtor.newInstance(coldTokens);
        coldParser.removeErrorListeners();
        coldParser.getInterpreter().setPredictionMode(PredictionMode.LL_EXACT_AMBIG_DETECTION);
        coldParser.setProfile(true);
        startMethod.invoke(coldParser);
        long coldT2 = System.nanoTime();
        double coldLexMs = (coldT1 - coldT0) / 1e6;
        double coldParseMs = (coldT2 - coldT1) / 1e6;

        final int lexPasses = 3;
        final int nFiles = files.length;
        byte[][] rawFiles = new byte[nFiles][];
        long[] lineCounts = new long[nFiles];
        long[] bestLexNs = new long[nFiles];
        CommonTokenStream[] bestTokens = new CommonTokenStream[nFiles];
        int[] bestLexErrs = new int[nFiles];
        Arrays.fill(bestLexNs, Long.MAX_VALUE);

        for (int i = 0; i < nFiles; i++) {
            Path p = Path.of(files[i]);
            byte[] raw = Files.readAllBytes(p);
            rawFiles[i] = raw;
            long lines = 1;
            for (byte b : raw) {
                if (b == '\n') lines++;
            }
            lineCounts[i] = lines;
        }

        // Interleave lexer passes across all files so no file is lexed twice in a row.
        // Start Pass 1 at index 1 (wrapping to 0) when nFiles > 1 to avoid repeating files[0] right after cold warmup.
        for (int pass = 0; pass < lexPasses; pass++) {
            int offset = (pass == 0 && nFiles > 1) ? 1 : 0;
            for (int k = 0; k < nFiles; k++) {
                int i = (k + offset) % nFiles;
                Path p = Path.of(files[i]);
                CharStream input = CharStreams.fromPath(p);
                Lexer lexer = (Lexer) lexerCtor.newInstance(input);
                lexer.removeErrorListeners();
                final int[] lexErrCount = {0};
                lexer.addErrorListener(new BaseErrorListener() {
                    @Override
                    public void syntaxError(Recognizer<?, ?> r, Object o, int l, int c, String m, RecognitionException e) {
                        lexErrCount[0]++;
                    }
                });
                if (vocab == null) {
                    vocab = lexer.getVocabulary();
                }

                CommonTokenStream tokens = new CommonTokenStream(lexer);
                long t0 = System.nanoTime();
                tokens.fill();
                long t1 = System.nanoTime();
                long lexNs = t1 - t0;

                lexerDfaStates = Math.max(lexerDfaStates,
                        lexer.getInterpreter().getDFA(Lexer.DEFAULT_MODE).states.size());

                if (lexNs < bestLexNs[i]) {
                    bestLexNs[i] = lexNs;
                    bestTokens[i] = tokens;
                    bestLexErrs[i] = lexErrCount[0];
                }
            }
        }

        for (int i = 0; i < nFiles; i++) {
            String pathStr = files[i];
            Path p = Path.of(pathStr);
            byte[] raw = rawFiles[i];
            long lineCount = lineCounts[i];

            CommonTokenStream tokens = bestTokens[i];
            List<Token> tokList = tokens.getTokens();
            int tokCount = tokList.size();
            for (Token t : tokList) {
                if (t.getType() == Token.EOF) continue;
                tokenTypeCounts.merge(t.getType(), 1L, Long::sum);
                if (t.getChannel() == Token.DEFAULT_CHANNEL) {
                    totalDefaultTokens++;
                } else {
                    totalHiddenTokens++;
                }
            }

            Parser parser = (Parser) parserCtor.newInstance(tokens);
            if (ruleNames == null) {
                ruleNames = parser.getRuleNames();
            }
            parser.removeErrorListeners();
            DiagCollector diag = new DiagCollector(p.getFileName().toString(), ruleNames, tokens);
            parser.addErrorListener(diag);
            parser.getInterpreter().setPredictionMode(PredictionMode.LL_EXACT_AMBIG_DETECTION);
            parser.setProfile(true);

            long t2 = System.nanoTime();
            startMethod.invoke(parser);
            long t3 = System.nanoTime();

            for (String s : diag.conflictSamples) {
                if (allConflictSamples.size() < 20 && globalSeenSamples.add(s)) {
                    allConflictSamples.add(s);
                }
            }

            DecisionInfo[] infos = parser.getParseInfo().getDecisionInfo();
            ATN atn = parser.getATN();
            for (DecisionInfo di : infos) {
                if (di.invocations == 0) continue;
                AggDecision ad = aggDecisions.computeIfAbsent(di.decision, d -> {
                    AggDecision x = new AggDecision();
                    x.decision = d;
                    x.ruleName = parser.getRuleNames()[atn.decisionToState.get(d).ruleIndex];
                    return x;
                });
                ad.invocations += di.invocations;
                ad.timeNs += di.timeInPrediction;
                ad.sllLook += di.SLL_TotalLook;
                ad.llLook += di.LL_TotalLook;
                ad.llFallback += di.LL_Fallback;
                ad.ambiguities += di.ambiguities.size();
                ad.ctxSens += di.contextSensitivities.size();
            }

            FileStat fs = new FileStat();
            fs.path = pathStr;
            fs.bytes = raw.length;
            fs.lines = lineCount;
            fs.tokens = tokCount;
            fs.lexMs = bestLexNs[i] / 1e6;
            fs.parseMs = (t3 - t2) / 1e6;
            fs.lexErrors = bestLexErrs[i];
            fs.parseErrors = diag.errors;
            fileStats.add(fs);

            totalBytes += raw.length;
            totalLines += lineCount;
            totalTokens += tokCount;
            totalLexNs += bestLexNs[i];
            totalParseNs += (t3 - t2);
            totalLexErrors += bestLexErrs[i];
            totalParseErrors += diag.errors;
        }

        boolean useColor = System.getenv("NO_COLOR") == null;
        String reset = useColor ? "\u001B[0m" : "";
        String bold = useColor ? "\u001B[1m" : "";
        String gray = useColor ? "\u001B[90m" : "";
        String green = useColor ? "\u001B[32m" : "";
        String yellow = useColor ? "\u001B[33m" : "";
        String red = useColor ? "\u001B[31m" : "";

        // Block 1: Tokenizer Summary
        double totalLexMs = totalLexNs / 1e6;
        double mbPerSec = totalLexNs > 0 ? (totalBytes / (1024.0 * 1024.0)) / (totalLexNs / 1e9) : 0.0;
        double kTokPerSec = totalLexNs > 0 ? (totalTokens / 1000.0) / (totalLexNs / 1e9) : 0.0;
        double hiddenPct = nonEofPct(totalHiddenTokens, totalDefaultTokens + totalHiddenTokens);

        String lexErrColor = totalLexErrors == 0 ? green : red;
        String lexSpeedColor = mbPerSec >= 10.0 ? green : (mbPerSec >= 3.0 ? yellow : red);
        String lexTimeColor = totalLexMs <= 50.0 ? green : (totalLexMs <= 200.0 ? yellow : red);
        String dfaColor = lexerDfaStates <= 1000 ? green : (lexerDfaStates <= 3000 ? yellow : red);

        System.out.printf("%sCold JIT Warmup%s (%s): lex=%.2f ms, parse=%.2f ms, total=%.2f ms %s(excluded from totals below)%s%n%n",
                bold, reset, coldPath.getFileName(), coldLexMs, coldParseMs, coldLexMs + coldParseMs, gray, reset);

        System.out.println("================================================================================");
        System.out.println(bold + "TOKENIZER SUMMARY (best of " + lexPasses + " interleaved passes per file)" + reset);
        System.out.println("================================================================================");
        System.out.printf("Files: %d | Bytes: %,d | Lines: %,d | Lex Errors: %d%n",
                files.length, totalBytes, totalLines, totalLexErrors);
        System.out.printf("Tokens: %,d total (%,d default, %,d hidden) | Time: %.2f ms (%.2f MB/s, %.1f ktok/s)%n",
                totalTokens, totalDefaultTokens, totalHiddenTokens, totalLexMs, mbPerSec, kTokPerSec);

        System.out.println("\nPer-file lexer & parser overview:");
        System.out.printf("  %-58s %9s %8s %9s %9s %5s%n", "File", "Bytes", "Tokens", "Lex(ms)", "Parse(ms)", "Err");
        for (FileStat fs : fileStats) {
            String name = fs.path;
            if (name.length() > 58) {
                name = "..." + name.substring(name.length() - 55);
            }
            System.out.printf("  %-58s %9d %8d %9.2f %9.2f %5d%n",
                    name, fs.bytes, fs.tokens, fs.lexMs, fs.parseMs, fs.lexErrors + fs.parseErrors);
        }

        List<Map.Entry<Integer, Long>> sortedToks = new ArrayList<>(tokenTypeCounts.entrySet());
        sortedToks.sort((a, b) -> Long.compare(b.getValue(), a.getValue()));
        System.out.println("\nTop 12 token types:");
        long nonEofTokens = totalDefaultTokens + totalHiddenTokens;
        for (int i = 0; i < Math.min(12, sortedToks.size()); i++) {
            Map.Entry<Integer, Long> e = sortedToks.get(i);
            String sym = vocab.getSymbolicName(e.getKey());
            if (sym == null) sym = vocab.getDisplayName(e.getKey());
            double pct = nonEofTokens > 0 ? (100.0 * e.getValue() / nonEofTokens) : 0.0;
            System.out.printf("  %-24s %9d (%5.1f%%)%n", sym, e.getValue(), pct);
        }

        System.out.println("\nTokenizer Bottom Line:");
        System.out.printf("  %-22s %s%-18s%s  %s(0 = valid; any error means unrecognized characters)%s%n",
                "Lex Errors:", lexErrColor, totalLexErrors, reset, gray, reset);
        System.out.printf("  %-22s %s%-18s%s  %s(higher is better; tokenization throughput)%s%n",
                "Lex Speed:", lexSpeedColor, String.format("%.2f MB/s", mbPerSec), reset, gray, reset);
        System.out.printf("  %-22s %s%-18s%s  %s(lower is better; total time spent lexing)%s%n",
                "Lex Time:", lexTimeColor, String.format("%.2f ms", totalLexMs), reset, gray, reset);
        System.out.printf("  %-22s %s%-18s%s  %s(lower is better; fewer states = simpler lexer rules)%s%n",
                "Lexer DFA States:", dfaColor, String.format("%,d", lexerDfaStates), reset, gray, reset);
        System.out.printf("  %-22s %-18s  %s(informational; comments/non-default channel tokens)%s%n",
                "Hidden Tokens:", String.format("%,d (%.1f%%)", totalHiddenTokens, hiddenPct), gray, reset);

        // Block 2: Rules Processing Summary
        long sumInvoc = 0, sumSllLook = 0, sumLlLook = 0, sumLlBack = 0, sumAmbig = 0, sumCtxSens = 0, sumDecNs = 0;
        for (AggDecision ad : aggDecisions.values()) {
            sumInvoc += ad.invocations;
            sumSllLook += ad.sllLook;
            sumLlLook += ad.llLook;
            sumLlBack += ad.llFallback;
            sumAmbig += ad.ambiguities;
            sumCtxSens += ad.ctxSens;
            sumDecNs += ad.timeNs;
        }
        double totalParseMs = totalParseNs / 1e6;
        double fallbackPct = sumInvoc > 0 ? (100.0 * sumLlBack / sumInvoc) : 0.0;

        System.out.println("\n================================================================================");
        System.out.println("RULES PROCESSING SUMMARY (PredictionMode: LL_EXACT_AMBIG_DETECTION)");
        System.out.println("================================================================================");
        System.out.printf("Parse Time: %.2f ms | Syntax Errors: %d | Active Decisions: %d%n",
                totalParseMs, totalParseErrors, aggDecisions.size());
        System.out.printf("Invocations: %,d | SLL Lookahead: %,d | LL Lookahead: %,d%n",
                sumInvoc, sumSllLook, sumLlLook);
        System.out.printf("LL Fallbacks: %,d (%.2f%%) | Ambiguities: %,d | Context Sensitivities: %,d%n",
                sumLlBack, fallbackPct, sumAmbig, sumCtxSens);

        List<AggDecision> sortedDecs = new ArrayList<>(aggDecisions.values());
        sortedDecs.sort((a, b) -> Long.compare(b.timeNs, a.timeNs));

        System.out.printf("%nTop %d decisions by prediction time:%n", Math.min(topN, sortedDecs.size()));
        System.out.printf("  %-5s %-28s %9s %6s %9s %9s %9s %8s %7s %7s%n",
                "Dec", "Rule", "Time(ms)", "%Time", "Invoc", "SLL_Look", "LL_Look", "LL_Back", "Ambig", "CtxSens");
        for (int i = 0; i < Math.min(topN, sortedDecs.size()); i++) {
            AggDecision ad = sortedDecs.get(i);
            double pct = sumDecNs > 0 ? (100.0 * ad.timeNs / sumDecNs) : 0.0;
            System.out.printf("  %-5d %-28s %9.2f %5.1f%% %9d %9d %9d %8d %7d %7d%n",
                    ad.decision, ad.ruleName, ad.timeNs / 1e6, pct,
                    ad.invocations, ad.sllLook, ad.llLook,
                    ad.llFallback, ad.ambiguities, ad.ctxSens);
        }

        if (!allConflictSamples.isEmpty()) {
            System.out.println("\nSample ambiguities (first occurrence per decision+alts):");
            for (String s : allConflictSamples) {
                System.out.println(s);
            }
        }

        // Bottom-line summary
        double sllPct = sumInvoc > 0 ? (100.0 * (sumInvoc - sumLlBack) / sumInvoc) : 100.0;
        double avgSllLook = sumInvoc > 0 ? ((double) sumSllLook / sumInvoc) : 0.0;
        int totalErrors = totalLexErrors + totalParseErrors;

        String errColor = totalErrors == 0 ? green : red;
        String sllColor = sllPct >= 99.0 ? green : (sllPct >= 95.0 ? yellow : red);
        String llBackColor = sumLlBack == 0 ? green : (fallbackPct < 5.0 ? yellow : red);
        String ambigColor = sumAmbig == 0 ? green : (sumAmbig < 50 ? yellow : red);
        String lookColor = avgSllLook <= 2.0 ? green : (avgSllLook <= 4.0 ? yellow : red);

        System.out.println("\n================================================================================");
        System.out.println(bold + "BOTTOM LINE SUMMARY" + reset);
        System.out.println("================================================================================");
        System.out.printf("  %-22s %s%-14s%s  %s(0 = valid; any error breaks parsing)%s%n",
                "Lex + Parse Errors:", errColor, totalErrors, reset, gray, reset);
        System.out.printf("  %-22s %s%-14s%s  %s(higher is better; 100%% = fast SLL without LL fallback)%s%n",
                "SLL Fast-Path Rate:", sllColor, String.format("%.2f%%", sllPct), reset, gray, reset);
        System.out.printf("  %-22s %s%-14s%s  %s(lower is better; 0 = no expensive full-LL backtracking)%s%n",
                "LL Fallbacks:", llBackColor, String.format("%,d (%.2f%%)", sumLlBack, fallbackPct), reset, gray, reset);
        System.out.printf("  %-22s %s%-14s%s  %s(lower is better; 0 = no conflicting grammar rules)%s%n",
                "Ambiguities:", ambigColor, String.format("%,d", sumAmbig), reset, gray, reset);
        System.out.printf("  %-22s %s%-14s%s  %s(lower is better; ~1-2 = minimal lookahead per decision)%s%n",
                "Avg SLL Lookahead:", lookColor, String.format("%.2f tok/dec", avgSllLook), reset, gray, reset);
        System.out.printf("  %-22s %-14s  %s(lower is better; total lex + parse time)%s%n",
                "Total Time:", String.format("%.1f ms", totalLexMs + totalParseMs), gray, reset);
    }

    private static double nonEofPct(long part, long total) {
        return total > 0 ? (100.0 * part / total) : 0.0;
    }
}
