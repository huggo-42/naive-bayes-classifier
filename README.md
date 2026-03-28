> I coded this following along tsoding live stream [vod](https://www.youtube.com/watch?v=JsfOXk7qmSM)

# Naive Bayes Classifier

Naive Bayes Classifier for spam filter.

Statistical model

You have two sets of emails: one set is spam, the other set is not spam

Conditional Probability

          P(B|A)P(A)
P(A|B) = ------------
             P(B)

- P(A|B) - The probability of event A happening given that event B is true or happen
- P(B|A) - The probability of event B happening given that event A is true or happen
- P(A)   - Multipled by the probability of A itself
- P(B)   - Dived by the probability of B

We need sets of classes
C = { Spam, ham }

The formula to determine if a document is a spam

D - Document
C - Class

          P(C|D)P(D)
P(D|C) = ------------
             P(C)

--------------------------------------------------------------------------------

# Necessary data

[Enron-Spam in pre-processed form](https://www2.aueb.gr/users/ion/data/enron-spam/)

- Download enron1, enron2, enron3, enron4, enron5 and enron6 and  put in the root of the project
