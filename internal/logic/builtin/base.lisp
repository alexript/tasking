// Base business-logic definitions shipped with tasking.
//
// This is the built-in layer of the logic sources: personal and project
// layers load after it and may override these definitions by name. The
// dialect is zygomys — see the project plan, section 11: conditions use
// (cond test then ... default), quoting uses (quote x), and there is no
// single-quote shorthand.

(defn logicMin [a b] (cond (< a b) a b))

(defn logicMax [a b] (cond (> a b) a b))

// Clamp value into the inclusive [low, high] range.
(defn logicClamp [value low high]
  (cond (< value low) low
        (> value high) high
        value))

// Append two lists, tolerating nil (the empty list) on either side.
(defn logicAppend [left right]
  (cond (empty? left) right
        (cons (first left) (logicAppend (rest left) right))))
