/* Why a server converts a video, in plain words, and what would stop it. The names come from Jellyfin and Emby. */
type Why = [rank: number, label: string, fix: string];

const CODEC = 'Use an app that supports this format, such as the desktop app, or keep a second copy in H.264';
export const WHY: Record<string, Why> = {
  VideoCodecNotSupported: [1, "Player can't show this video format", CODEC],
  VideoCodecTagNotSupported: [1, "Player can't show this video format", CODEC],
  VideoRangeTypeNotSupported: [2, "Player can't show this HDR type", 'Play it on a screen with HDR or Dolby Vision, or keep an SDR copy'],
  VideoProfileNotSupported: [3, 'Video profile not supported', CODEC],
  VideoLevelNotSupported: [3, 'Video level not supported', CODEC],
  VideoBitDepthNotSupported: [3, "Player can't show 10-bit video", CODEC],
  VideoResolutionNotSupported: [3, 'Resolution too high for the player', 'Keep a 1080p copy next to the large one'],
  VideoFramerateNotSupported: [3, 'Frame rate not supported', CODEC],
  RefFramesNotSupported: [3, 'Video too complex for the player', CODEC],
  AnamorphicVideoNotSupported: [3, 'Stretched pixels not supported', CODEC],
  InterlacedVideoNotSupported: [3, 'Interlaced video not supported', 'Convert the file once to progressive video'],
  ContainerBitrateExceedsLimit: [
    4,
    'Bitrate limit reached',
    'Raise the streaming limit in Jellyfin or in the app, if the connection allows it',
  ],
  VideoBitrateNotSupported: [4, 'Video bitrate too high', 'Raise the quality setting in the app, if the connection allows it'],
  AudioBitrateNotSupported: [6, 'Audio bitrate too high', 'Raise the quality setting in the app'],
  SubtitleCodecNotSupported: [5, 'Subtitles burned into the picture', 'Text subtitles such as SRT can be sent as they are'],
  AudioCodecNotSupported: [6, 'Audio format not supported', 'Add a stereo AAC track next to the original sound'],
  AudioChannelsNotSupported: [6, 'Too many audio channels', 'Add a stereo track next to the surround sound'],
  AudioProfileNotSupported: [6, 'Audio profile not supported', 'Add a stereo AAC track next to the original sound'],
  AudioSampleRateNotSupported: [6, 'Audio sample rate not supported', 'Add a stereo AAC track next to the original sound'],
  AudioBitDepthNotSupported: [6, 'Audio bit depth not supported', 'Add a stereo AAC track next to the original sound'],
  AudioIsExternal: [6, 'Sound is in a separate file', 'Put the audio track inside the video file'],
  SecondaryAudioNotSupported: [6, "App can't switch audio tracks", 'Make the wanted track the first one in the file'],
  ContainerNotSupported: [7, 'File type not supported', 'Files in MP4 play in more apps than MKV'],
  StreamCountExceedsLimit: [7, 'Too many tracks in the file', 'Remove audio and subtitle tracks nobody uses'],
  UnknownVideoStreamInfo: [8, 'Video details unknown', 'Let Jellyfin scan the file again'],
  UnknownAudioStreamInfo: [8, 'Audio details unknown', 'Let Jellyfin scan the file again'],
  DirectPlayError: [8, 'Playing it directly failed', 'The app gave up on the original file. Check the app and the network'],
};
export const whyOf = (code: string): Why =>
  WHY[code] || [
    9,
    code
      ? code
          .replace(/([a-z])([A-Z])/g, '$1 $2')
          .toLowerCase()
          .replace(/^./, (x) => x.toUpperCase())
      : 'Reason not given',
    '',
  ];
/* a play can have several reasons; the one that costs the most comes first */
export const mainWhy = (l: string[]) => l.map(whyOf).sort((a, b) => a[0] - b[0])[0] || whyOf('');
