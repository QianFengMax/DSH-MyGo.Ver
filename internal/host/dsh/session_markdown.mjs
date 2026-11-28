// Compatibility formatter from the fixed upstream session-log-export/src/markdown.ts.
// Source SHA256: df31523d62cd8a9d43602d586d1758fbc870a98302f008bdecdea258065d4841
const UNTITLED_SESSION_MARKDOWN_TITLE = 'Untitled Session';
export function formatSessionMarkdown(events, sourcePath) {
    const title = events.findLast((event)=>event.type === 'session/title')?.data.title;
    const sections = [
        `# ${normalizedTitle(title)}`
    ];
    if (sourcePath !== undefined && sourcePath !== '') {
        sections.push(`Session file:

${fenced(sourcePath, 'text', false)}`);
    }
    for (const turn of collectTurns(events)){
        const finalIndex = finalReplyIndex(turn.segments);
        const end = finalIndex < 0 ? turn.segments.length : finalIndex;
        let pending = [];
        for (const segment of turn.segments.slice(0, end)){
            if (segment.kind === 'user') {
                if (pending.length > 0) {
                    sections.push(collapsibleSection(pending));
                    pending = [];
                }
                sections.push(quote(segment.text));
            } else {
                pending.push(segment);
            }
        }
        if (pending.length > 0) sections.push(collapsibleSection(pending));
        const final = turn.segments[finalIndex];
        const finalText = final?.kind === 'assistant' ? closeUnfinishedFence(trimBlankEdgeLines(final.text)) : '';
        if (finalText !== '') sections.push(finalText);
    }
    return `${sections.join('\n\n').trimEnd()}\n`;
}
function normalizedTitle(title) {
    const line = title?.replace(/\r\n?|\n/gu, ' ').trim() ?? '';
    return line === '' ? UNTITLED_SESSION_MARKDOWN_TITLE : line;
}
function collectTurns(events) {
    const turns = [];
    let current;
    const begin = ()=>{
        current = {
            segments: [],
            calls: new Map()
        };
        turns.push(current);
        return current;
    };
    const active = ()=>current ?? begin();
    for (const event of events){
        switch(event.type){
            case 'turn/start':
                begin();
                break;
            case 'turn/end':
                current = undefined;
                break;
            case 'user/message':
                {
                    if (event.surfaceOp !== 'append' || event.data.source.kind !== 'user') break;
                    const text = visibleContent(event.data.content);
                    if (text !== '') active().segments.push({
                        kind: 'user',
                        text
                    });
                    break;
                }
            case 'assistant/message':
                {
                    if (event.surfaceOp !== 'append') break;
                    const message = event.data.message;
                    const text = assistantText(message);
                    const toolCalls = message.content.some((block)=>block.type === 'tool-call');
                    if (trimBlankEdgeLines(text) !== '') active().segments.push({
                        kind: 'assistant',
                        text,
                        toolCalls
                    });
                    break;
                }
            case 'tool/call':
                {
                    const turn = active();
                    const entry = {
                        kind: 'tool',
                        name: event.data.name,
                        arguments: event.data.arguments,
                        result: undefined
                    };
                    turn.segments.push(entry);
                    turn.calls.set(String(event.data.callId), entry);
                    break;
                }
            case 'tool/result':
                {
                    if (event.surfaceOp !== 'append') break;
                    const turn = active();
                    const callId = String(event.data.message.toolCallId);
                    let entry = turn.calls.get(callId);
                    if (entry === undefined) {
                        entry = {
                            kind: 'tool',
                            name: 'unknown',
                            arguments: '',
                            result: undefined
                        };
                        turn.segments.push(entry);
                        turn.calls.set(callId, entry);
                    }
                    entry.result = toolResult(event.data);
                    break;
                }
            default:
                break;
        }
    }
    return turns.filter((turn)=>turn.segments.length > 0);
}
function finalReplyIndex(segments) {
    const index = segments.length - 1;
    const entry = segments[index];
    return entry?.kind === 'assistant' && !entry.toolCalls ? index : -1;
}
function collapsibleSection(entries) {
    const summary = entries.length === 1 ? '1 previous message' : `${String(entries.length)} previous messages`;
    const body = entries.map(renderEntry).join('\n\n');
    return `<details><summary>${summary}</summary>\n\n${body}\n\n</details>`;
}
function renderEntry(entry) {
    if (entry.kind === 'assistant') {
        const text = escapeWrapperTagsOutsideFences(closeUnfinishedFence(trimBlankEdgeLines(entry.text)));
        return `**Assistant**\n\n${text}`;
    }
    const heading = `**Tool: \`${escapeWrapperTags(entry.name)}\`**`;
    const argumentsText = entry.arguments === '' ? '(no arguments)' : fenced(jsonArguments(entry.arguments), 'json');
    const result = entry.result;
    const resultHeading = result?.isError === true ? '**Result (error)**' : '**Result**';
    let resultBody = '';
    if (result === undefined) {
        resultBody = '(no result recorded)';
    } else if (result.reason !== undefined && result.reason !== '') {
        resultBody = `Error: ${escapeWrapperTags(result.reason)}`;
        if (result.text !== '') resultBody += `\n\n${fenced(result.text)}`;
    } else if (result.text === '') {
        resultBody = '(no output)';
    } else {
        resultBody = fenced(result.text);
    }
    return `${heading}\n\n${argumentsText}\n\n${resultHeading}\n\n${resultBody}`;
}
function visibleContent(content) {
    const parts = [];
    for (const block of content){
        switch(block.type){
            case 'text':
                if (block.text !== '') parts.push(block.text);
                break;
            case 'image':
                parts.push(imageLabel(block.attachment));
                break;
            case 'file':
                parts.push(fileLabel(block.attachment));
                break;
            default:
                break;
        }
    }
    return parts.join('\n\n');
}
function assistantText(message) {
    return visibleContent(message.content);
}
function toolResult(data) {
    return {
        text: visibleContent(data.message.content),
        isError: data.message.isError === true,
        reason: data.error?.reason
    };
}
function quote(text) {
    const normalized = text.replace(/\r\n?/gu, '\n').replace(/\n+$/u, '');
    return normalized.split('\n').map((line)=>line === '' ? '>' : `> ${line}`).join('\n');
}
function imageLabel(ref) {
    return `[Image: ${labelName(ref.name)} (${String(ref.width)}×${String(ref.height)}, ${String(ref.bytes)} bytes)]`;
}
function fileLabel(ref) {
    return `[File: ${labelName(ref.name)} (${String(ref.bytes)} bytes)]`;
}
function labelName(name) {
    const normalized = name?.replace(/\s+/gu, ' ').replace(/\]/gu, '\\]').trim() ?? '';
    return normalized === '' ? 'attachment' : normalized;
}
function jsonArguments(argumentsText) {
    let parsed;
    try {
        parsed = JSON.parse(argumentsText);
    } catch  {
        return argumentsText;
    }
    return JSON.stringify(parsed, null, 2);
}
function fenced(text, language = '', trimTrailing = true) {
    const content = trimTrailing ? text.replace(/\n+$/u, '') : text;
    let longest = 0;
    for (const match of content.matchAll(/`+/gu))longest = Math.max(longest, match[0].length);
    const fence = '`'.repeat(Math.max(3, longest + 1));
    return `${fence}${language}\n${content}\n${fence}`;
}
function trimBlankEdgeLines(text) {
    const lines = text.replace(/\r\n?/gu, '\n').split('\n');
    let start = 0;
    let end = lines.length;
    while(start < end && lines[start]?.trim() === '')start += 1;
    while(end > start && lines[end - 1]?.trim() === '')end -= 1;
    return lines.slice(start, end).join('\n');
}
function scanMarkdown(markdown) {
    const lines = markdown.replace(/\r\n?/gu, '\n').split('\n');
    const scanned = [];
    let fence;
    let indented = false;
    for (const line of lines){
        if (fence !== undefined) {
            scanned.push({
                text: line,
                code: true
            });
            if (closesFence(line, fence)) fence = undefined;
            continue;
        }
        const opening = openingFence(line);
        if (opening !== undefined) {
            fence = opening;
            indented = false;
            scanned.push({
                text: line,
                code: true
            });
            continue;
        }
        if (/^(?: {4}|\t)/u.test(line)) {
            indented = true;
            scanned.push({
                text: line,
                code: true
            });
            continue;
        }
        scanned.push({
            text: line,
            code: indented && line.trim() === ''
        });
        if (line.trim() !== '') indented = false;
    }
    return {
        lines: scanned,
        openFence: fence
    };
}
function openingFence(line) {
    const opening = /^ {0,3}(`{3,}|~{3,})(.*)$/u.exec(line);
    if (opening === null) return undefined;
    const marker = String(opening[1]);
    const info = String(opening[2]);
    if (marker.startsWith('`') && info.includes('`')) return undefined;
    return {
        character: marker.slice(0, 1),
        length: marker.length
    };
}
function closesFence(line, fence) {
    const closing = new RegExp(`^ {0,3}${fence.character}{${String(fence.length)},}\\s*$`, 'u');
    return closing.test(line);
}
function closeUnfinishedFence(markdown) {
    const scan = scanMarkdown(markdown);
    if (scan.openFence === undefined) return markdown;
    const content = markdown.replace(/\n+$/u, '');
    return `${content}\n${scan.openFence.character.repeat(scan.openFence.length)}`;
}
function escapeWrapperTagsOutsideFences(markdown) {
    return scanMarkdown(markdown).lines.map((line)=>line.code ? line.text : escapeWrapperTags(line.text)).join('\n');
}
function escapeWrapperTags(text) {
    return text.replace(/<(?=\/?(?:details|summary)(?=[\s/>]))/giu, '&lt;');
}
