-- SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
-- SPDX-License-Identifier: GPL-2.0-or-later

{-# LANGUAGE LambdaCase #-}

-- | hsyaml-json reads YAML documents with HsYAML for the go-openapi consensus runner.
--
-- It reads one request per line on stdin, {"src":"<base64>"}, and writes one answer per line on stdout, until its
-- input ends:
--
-- > {"verdict":"accept","docs":1,"json":["{\"a\":1}"],"events":["+STR","+DOC",...]}
-- > {"verdict":"refuse","refusedBy":"parser","message":"[1:3] ...","events":["+STR",...]}
--
-- The verdict is parseEvents' first, then decodeNode's, with the library's defaults: the core schema, duplicate keys
-- refused, cycles refused. A failure after a clean parse is the composer's when it is about an alias, a cycle or a
-- duplicate key, and the loader's otherwise.
--
-- A document's value is written as JSON with each mapping key named as the corpus names it: null, true and false,
-- an integer in decimal, a float in its shortest form with a ".0" when that has no point or exponent, a string as
-- it is. A document whose value JSON cannot write (a collection used as a key, an infinity, a NaN) is written as "".
--
-- An accepted stream also gets a round trip: each document written back with encodeNode, read again with decodeNode,
-- and compared with the first reading in HsYAML's own types, a NaN equal to a NaN.
--
-- HsYAML throws an exception, instead of returning an error, on input that is not UTF-8 and on an escape past
-- U+10FFFF. The library refuses the document either way, so an exception while answering one document becomes a
-- refusal by the parser whose message starts "exception: ", and the loop goes on.
module Main (main) where

import           Control.Exception      (SomeException, evaluate, try)
import qualified Data.ByteString        as BS
import qualified Data.ByteString.Base64 as B64
import qualified Data.ByteString.Char8  as BC
import qualified Data.ByteString.Lazy   as BL
import           Data.Char              (ord)
import           Data.List              (intercalate, isInfixOf)
import qualified Data.Map               as Map
import qualified Data.Text              as T
import qualified Data.Text.Encoding     as TE
import           Data.YAML              (Doc (..), Node (..), Pos (..), Scalar (..), decodeNode, encodeNode)
import           Data.YAML.Event        (EvPos (..), Event (Alias, Comment, DocumentEnd, DocumentStart, MappingEnd,
                                                MappingStart, SequenceEnd, SequenceStart, StreamEnd,
                                                StreamStart),
                                         NodeStyle (..), ScalarStyle (..), parseEvents, tagToText)
import qualified Data.YAML.Event        as YE
import           Numeric                (floatToDigits, showHex)
import           System.IO
import           System.IO.Unsafe       (unsafePerformIO)

main :: IO ()
main = do
  hSetBinaryMode stdin True
  hSetBinaryMode stdout True
  hSetBuffering stdout (BlockBuffering Nothing)
  loop
  where
    loop = do
      eof <- isEOF
      if eof
        then pure ()
        else do
          line <- BC.getLine
          out <- answerSafely line
          BS.hPut stdout (TE.encodeUtf8 (T.pack out))
          BS.hPut stdout (BC.pack "\n")
          hFlush stdout
          loop

-- | answerSafely is 'answer' for one request line, with an exception turned into a refusal by the parser.
answerSafely :: BS.ByteString -> IO String
answerSafely line = do
  r <- try (evaluate (forced (either errorAnswer answer (request line))))
  pure $ case r of
    Left e  -> object [("verdict", str "refuse"), ("refusedBy", str "parser"),
                       ("message", str ("exception: " ++ firstLine (show (e :: SomeException))))]
    Right s -> s
  where
    forced s = length s `seq` s

-- | request reads {"src":"<base64>"}, as the runner's encoding/json writes it, or {"src":null} for no bytes.
request :: BS.ByteString -> Either String BS.ByteString
request line =
  case BC.stripPrefix (BC.pack "{\"src\":") (BC.strip line) >>= BC.stripSuffix (BC.pack "}") of
    Nothing -> Left "a request is not {\"src\": ...}"
    Just v
      | v == BC.pack "null" -> Right BS.empty
      | otherwise -> case BC.stripPrefix (BC.pack "\"") v >>= BC.stripSuffix (BC.pack "\"") of
          Nothing -> Left "src is not a string"
          Just b64 -> either (Left . ("src is not base64: " ++)) Right (B64.decode b64)

answer :: BS.ByteString -> String
answer src =
  case parsed (parseEvents lsrc) of
    (events, Just (pos, msg)) ->
      object [("verdict", str "refuse"), ("refusedBy", str "parser"), ("message", str (at pos msg)),
              ("events", array (map str events))]
    (events, Nothing) -> case decodeNode lsrc of
      Left (pos, msg) ->
        object [("verdict", str "refuse"), ("refusedBy", str (stageOf msg)), ("message", str (at pos msg)),
                ("events", array (map str events))]
      Right docs ->
        object [("verdict", str "accept"), ("docs", show (length docs)),
                ("json", array (map (str . maybe "" id . valueJSON . docRoot) docs)),
                ("events", array (map str events)),
                ("roundTrip", roundTrip (map docRoot docs))]
  where
    lsrc = BL.fromStrict src

-- | parsed returns the events of the stream in test.event form, comments left out, and the parse error that ended
-- them, if one did.
parsed :: [Either (Pos, String) EvPos] -> ([String], Maybe (Pos, String))
parsed = go []
  where
    go acc []                   = (reverse acc, Nothing)
    go acc (Left e : _)         = (reverse acc, Just e)
    go acc (Right ev : rest)    = case eEvent ev of
      Comment _ -> go acc rest
      e         -> go (eventText e : acc) rest

-- | stageOf names the stage of a failure after a clean parse.
stageOf :: String -> String
stageOf msg
  | any (`isInfixOf` msg) ["anchor not found", "cycle detected", "Duplicate key"] = "composer"
  | otherwise = "loader"

at :: Pos -> String -> String
at pos msg = "[" ++ show (posLine pos) ++ ":" ++ show (posColumn pos + 1) ++ "] " ++ firstLine msg

firstLine :: String -> String
firstLine = takeWhile (/= '\n')

errorAnswer :: String -> String
errorAnswer msg = object [("verdict", str "error"), ("message", str msg)]

-- * Round trip

-- | roundTrip writes each document back as YAML, reads it again, and compares the two readings. It stops at the first
-- document that does not come back the same, and names it by its index from zero.
roundTrip :: [Node Pos] -> String
roundTrip = go (0 :: Int)
  where
    go _ [] = object [("result", str "same")]
    go i (n : rest) =
      case encoded n of
        Left msg -> object [("result", str "unwritable"), ("doc", show i), ("message", str (firstLine msg))]
        Right yaml -> case decodeNode yaml of
          Left (_, msg) -> object [("result", str "unreadable"), ("doc", show i), ("yaml", str (cut yaml)),
                                   ("message", str (firstLine msg))]
          Right [Doc again]
            | sameNode n again -> go (i + 1) rest
            | otherwise        -> object [("result", str "different"), ("doc", show i), ("yaml", str (cut yaml)),
                                          ("again", str (maybe (show (fmap (const ()) again)) id (valueJSON again)))]
          Right docs -> object [("result", str "different"), ("doc", show i), ("yaml", str (cut yaml)),
                                ("again", str (show (length docs) ++ " documents"))]
    cut yaml = let t = T.unpack (TE.decodeUtf8With (\_ _ -> Just '\xFFFD') (BL.toStrict yaml))
               in if length t > 2048 then take 2048 t ++ "\n..." else t

-- | encoded is encodeNode for one document. encodeNode calls error on an event it cannot write; that error is the
-- round trip's result, unwritable, and not a refusal of the document, so it is caught here and returned as Left.
encoded :: Node Pos -> Either String BL.ByteString
encoded n = unsafePerformIO $ do
  r <- try (evaluate (let out = encodeNode [Doc (fmap (const ()) n)] in BL.length out `seq` out))
  pure $ case r of
    Left e    -> Left (show (e :: SomeException))
    Right out -> Right out

-- | sameNode compares two readings in HsYAML's types: tags, scalars and structure, with a NaN equal to a NaN.
sameNode :: Node a -> Node b -> Bool
sameNode (Anchor _ _ x) y                    = sameNode x y
sameNode x (Anchor _ _ y)                    = sameNode x y
sameNode (Scalar _ a) (Scalar _ b)           = sameScalar a b
sameNode (Sequence _ t xs) (Sequence _ u ys) = t == u && length xs == length ys && and (zipWith sameNode xs ys)
sameNode (Mapping _ t m) (Mapping _ u m')    =
  t == u && Map.size m == Map.size m' &&
  and (zipWith (\(k, v) (k', v') -> sameNode k k' && sameNode v v') (Map.toList m) (Map.toList m'))
sameNode _ _                                 = False

sameScalar :: Scalar -> Scalar -> Bool
sameScalar (SFloat a) (SFloat b) = (isNaN a && isNaN b) || a == b
sameScalar a b                   = a == b

-- * Values

valueJSON :: Node Pos -> Maybe String
valueJSON = \case
  Scalar _ s      -> scalarJSON s
  Anchor _ _ n    -> valueJSON n
  Sequence _ _ ns -> array <$> mapM valueJSON ns
  Mapping _ _ m   -> object <$> mapM member (Map.toList m)
  where
    member (k, v) = (,) <$> keyText k <*> valueJSON v

scalarJSON :: Scalar -> Maybe String
scalarJSON = \case
  SNull        -> Just "null"
  SBool b      -> Just (if b then "true" else "false")
  SInt i       -> Just (show i)
  SFloat d
    | isNaN d || isInfinite d -> Nothing
    | otherwise               -> Just (floatJSON d)
  SStr t       -> Just (str (T.unpack t))
  SUnknown _ t -> Just (str (T.unpack t))

-- | keyText names a key as the corpus does; a collection has no name.
keyText :: Node Pos -> Maybe String
keyText = \case
  Anchor _ _ n -> keyText n
  Scalar _ s   -> Just $ case s of
    SNull        -> "null"
    SBool b      -> if b then "true" else "false"
    SInt i       -> show i
    SFloat d     -> floatKey d
    SStr t       -> T.unpack t
    SUnknown _ t -> T.unpack t
  _            -> Nothing

-- | floatKey spells a float as Go's strconv.FormatFloat(f, 'g', -1, 64) does, with ".0" added when that leaves no
-- point or exponent, and the infinities and NaN as YAML spells them. Zero, negative zero too, is "0.0".
floatKey :: Double -> String
floatKey d
  | isNaN d      = ".nan"
  | isInfinite d = if d > 0 then ".inf" else "-.inf"
  | d == 0       = "0.0"
  | otherwise    = let out = (if d < 0 then "-" else "") ++ shortestG (abs d)
                   in if any (`elem` ".eE") out then out else out ++ ".0"

-- | floatJSON writes a finite float as a JSON number, 0.d1d2...dnE, with the digits of 'closestDigits'.
floatJSON :: Double -> String
floatJSON d
  | d == 0    = "0"
  | otherwise = (if d < 0 then "-" else "") ++ "0." ++ concatMap show ds ++ "e" ++ show dp
  where
    (ds, dp) = closestDigits (abs d)

-- | closestDigits returns the shortest digits that read back as x, and the decimal exponent, as floatToDigits does,
-- with the last digit chosen closest to x's exact value, as Go's strconv does. floatToDigits returns some shortest
-- digits, and for 159612.36157226562 it returns ...563, which reads back as the same Double but is not the closest.
closestDigits :: Double -> ([Int], Int)
closestDigits x = (toDigits best, dp + max 0 (length (show best) - n))
  where
    (ds, dp) = floatToDigits 10 x
    n = length ds
    scale = 10 ^^ (dp - n) :: Rational
    m0 = foldl (\acc dg -> acc * 10 + toInteger dg) 0 ds :: Integer
    exact = toRational x
    fits m = m > 0 && (fromRational (fromInteger m * scale) :: Double) == x
    best = snd (minimum [(abs (fromInteger m * scale - exact), m) | m <- [m0 - 1, m0, m0 + 1], fits m])
    -- One digit fewer is padded with a leading zero; one more, after a carry, raises the exponent above.
    toDigits m = let s = show m in map (\c -> fromEnum c - fromEnum '0') (replicate (n - length s) '0' ++ s)

-- | shortestG is Go's 'g' format with the shortest digits: %e when the exponent is below -4 or at least 6, else %f.
shortestG :: Double -> String
shortestG x
  | ex < -4 || ex >= 6 = eForm
  | otherwise          = fForm
  where
    (ds, dp) = closestDigits x
    digits = concatMap show ds
    nd = length ds
    ex = dp - 1
    eForm = take 1 digits ++ (if nd > 1 then "." ++ drop 1 digits else "") ++ "e" ++ (if ex < 0 then "-" else "+")
            ++ (let e = show (abs ex) in if length e < 2 then '0' : e else e)
    fForm
      | dp <= 0   = "0." ++ replicate (negate dp) '0' ++ digits
      | dp >= nd  = digits ++ replicate (dp - nd) '0'
      | otherwise = take dp digits ++ "." ++ drop dp digits

-- * Events, in yaml-test-suite test.event form

eventText :: Event -> String
eventText = \case
  StreamStart                         -> "+STR"
  StreamEnd                           -> "-STR"
  DocumentStart YE.NoDirEndMarker     -> "+DOC"
  DocumentStart _                     -> "+DOC ---"
  DocumentEnd True                    -> "-DOC ..."
  DocumentEnd False                   -> "-DOC"
  MappingStart anc tag Flow           -> "+MAP {}" ++ props anc tag
  MappingStart anc tag _              -> "+MAP" ++ props anc tag
  MappingEnd                          -> "-MAP"
  SequenceStart anc tag Flow          -> "+SEQ []" ++ props anc tag
  SequenceStart anc tag _             -> "+SEQ" ++ props anc tag
  SequenceEnd                         -> "-SEQ"
  Alias a                             -> "=ALI *" ++ T.unpack a
  YE.Scalar anc tag sty v             -> "=VAL" ++ props anc tag ++ style sty ++ escaped (T.unpack v)
  Comment c                           -> "=COMMENT " ++ escaped (T.unpack c)
  where
    props anc tag = maybe "" ((" &" ++) . T.unpack) anc ++ maybe "" (\t -> " <" ++ T.unpack t ++ ">") (tagToText tag)
    style = \case
      Plain        -> " :"
      DoubleQuoted -> " \""
      SingleQuoted -> " '"
      Literal _ _  -> " |"
      Folded _ _   -> " >"
    escaped = concatMap $ \case
      '\n' -> "\\n"
      '\t' -> "\\t"
      '\b' -> "\\b"
      '\r' -> "\\r"
      '\\' -> "\\\\"
      c    -> [c]

-- * JSON

object :: [(String, String)] -> String
object kvs = "{" ++ intercalate "," [str k ++ ":" ++ v | (k, v) <- kvs] ++ "}"

array :: [String] -> String
array xs = "[" ++ intercalate "," xs ++ "]"

-- | str writes s as a JSON string.
str :: String -> String
str s = "\"" ++ concatMap esc s ++ "\""
  where
    esc = \case
      '"'  -> "\\\""
      '\\' -> "\\\\"
      '\n' -> "\\n"
      '\r' -> "\\r"
      '\t' -> "\\t"
      c | ord c < 0x20 -> "\\u" ++ pad (showHex (ord c) "")
        | otherwise    -> [c]
    pad h = replicate (4 - length h) '0' ++ h
